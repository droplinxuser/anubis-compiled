package internal

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"strings"
	"sync"
)

// flateWriterPools holds one *sync.Pool of *flate.Writer per compression level.
//
// The pools are process-global on purpose. GzipMiddleware is constructed
// per-request at its RenderIndex call site (the wrapped handler embeds the
// request-specific challenge page), so a closure-local pool would be created
// empty, used once, and garbage collected on every challenge render; never
// actually reusing a writer. Keeping the pools here lets the ~1.18 MiB deflate
// buffers inside each writer survive across requests regardless of how often
// the middleware is rebuilt.
var flateWriterPools sync.Map // map[int]*sync.Pool

func flateWriterPool(level int) *sync.Pool {
	if p, ok := flateWriterPools.Load(level); ok {
		return p.(*sync.Pool)
	}
	p := &sync.Pool{
		New: func() any {
			fw, _ := flate.NewWriter(io.Discard, level)
			return fw
		},
	}
	actual, _ := flateWriterPools.LoadOrStore(level, p)
	return actual.(*sync.Pool)
}

// precompressed is a text many answers contain, with its deflate blocks.
type precompressed struct{ plain, deflated []byte }

// Filled while packages initialize and only read afterwards.
var precompressedTexts []precompressed

// PrecompressedText returns text and remembers its compressed form (uss).  The
// challenge page is mostly the same scripts and styles for every visitor:
// GzipMiddleware copies their blocks into the answer instead of compressing
// them again.  Call it from a package-level variable only.
func PrecompressedText(text string) string {
	var buf bytes.Buffer
	fw, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		panic(err)
	}
	// Flush, not Close: whole bytes, and no "last block" mark.
	if _, err := fw.Write([]byte(text)); err != nil {
		panic(err)
	}
	if err := fw.Flush(); err != nil {
		panic(err)
	}
	precompressedTexts = append(precompressedTexts, precompressed{[]byte(text), buf.Bytes()})
	return text
}

// nextPrecompressed finds the first remembered text in b.
func nextPrecompressed(b []byte) (at int, found *precompressed) {
	at = len(b)
	for i := range precompressedTexts {
		p := &precompressedTexts[i]
		if len(b) < len(p.plain) {
			continue
		}
		if j := bytes.Index(b, p.plain); j >= 0 && j < at {
			at, found = j, p
		}
	}
	return at, found
}

// gzipStream writes one gzip member (RFC 1952).  It exists next to
// compress/gzip because that cannot take blocks that are compressed already.
type gzipStream struct {
	w       io.Writer
	fw      *flate.Writer
	started bool
	pending bool // fw holds data that is not flushed
	crc     uint32
	size    uint32
}

func (s *gzipStream) start() error {
	if s.started {
		return nil
	}
	s.started = true
	// Deflate, no name, no time, system unknown.
	_, err := s.w.Write([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255})
	return err
}

func (s *gzipStream) Write(b []byte) (int, error) {
	if err := s.start(); err != nil {
		return 0, err
	}
	s.crc = crc32.Update(s.crc, crc32.IEEETable, b)
	s.size += uint32(len(b))
	for rest := b; len(rest) > 0; {
		at, p := nextPrecompressed(rest)
		if at > 0 {
			if _, err := s.fw.Write(rest[:at]); err != nil {
				return 0, err
			}
			s.pending = true
		}
		if p == nil {
			break
		}
		if s.pending {
			if err := s.fw.Flush(); err != nil {
				return 0, err
			}
			s.pending = false
		}
		if _, err := s.w.Write(p.deflated); err != nil {
			return 0, err
		}
		// What follows must not refer back across the copied blocks: fw does
		// not know them, so its distances would be wrong.
		s.fw.Reset(s.w)
		rest = rest[at+len(p.plain):]
	}
	return len(b), nil
}

func (s *gzipStream) Close() error {
	if err := s.start(); err != nil {
		return err
	}
	if err := s.fw.Close(); err != nil {
		return err
	}
	var end [8]byte
	binary.LittleEndian.PutUint32(end[:4], s.crc)
	binary.LittleEndian.PutUint32(end[4:], s.size)
	_, err := s.w.Write(end[:])
	return err
}

func GzipMiddleware(level int, next http.Handler) http.Handler {
	// Validate the level with the same range check gzip.NewWriterLevel uses,
	// but without allocating a throwaway ~1.18 MiB writer on every (per-request)
	// middleware construction. gzip only rejects out-of-range levels.
	if level < gzip.HuffmanOnly || level > gzip.BestCompression {
		panic(fmt.Sprintf("gzip: invalid compression level: %d", level))
	}

	pool := flateWriterPool(level)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Encoding", "gzip")
		fw := pool.Get().(*flate.Writer)
		fw.Reset(w)
		sink := &gzipStream{w: w, fw: fw}
		defer func() {
			_ = sink.Close()
			fw.Reset(io.Discard)
			pool.Put(fw)
		}()

		next.ServeHTTP(gzipResponseWriter{ResponseWriter: w, sink: sink}, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	sink *gzipStream
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.sink.Write(b)
}
