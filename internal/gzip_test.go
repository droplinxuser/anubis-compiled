package internal

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// gzipTestPayload returns a deterministic, compressible body so the gzip
// middleware tests and benchmark are comparable across runs.
func gzipTestPayload() []byte {
	payload := make([]byte, 4096)
	for i := range payload {
		payload[i] = byte(i)
	}
	return payload
}

func TestGzipMiddleware(t *testing.T) {
	payload := gzipTestPayload()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	})

	t.Run("compresses when client accepts gzip", func(t *testing.T) {
		h := GzipMiddleware(gzip.BestSpeed, inner)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("Content-Encoding = %q, want %q", got, "gzip")
		}

		gz, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatalf("response body is not valid gzip: %v", err)
		}
		got, err := io.ReadAll(gz)
		if err != nil {
			t.Fatalf("can't read gzip body: %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("decompressed body does not match original (got %d bytes, want %d)", len(got), len(payload))
		}
	})

	t.Run("passes through when client does not accept gzip", func(t *testing.T) {
		h := GzipMiddleware(gzip.BestSpeed, inner)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		if got := rec.Header().Get("Content-Encoding"); got != "" {
			t.Fatalf("Content-Encoding = %q, want empty", got)
		}
		if !bytes.Equal(rec.Body.Bytes(), payload) {
			t.Fatal("body was modified despite client not accepting gzip")
		}
	})
}

// TestGzipMiddlewareInvalidLevel covers the construction-time range check:
// an out-of-range compression level must panic up front rather than mid-request.
func TestGzipMiddlewareInvalidLevel(t *testing.T) {
	for _, tt := range []struct {
		name  string
		level int
	}{
		{"below-huffman-only", gzip.HuffmanOnly - 1},
		{"above-best-compression", gzip.BestCompression + 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("GzipMiddleware(%d, ...) did not panic on invalid level", tt.level)
				}
			}()
			GzipMiddleware(tt.level, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		})
	}
}

// GzipMiddleware is rebuilt on every request at its production
// call site (RenderIndex wraps the request-specific challenge page), so the
// *flate.Writer pool must outlive any single middleware instance. If the pool is
// ever moved back inside the closure, each request reallocates a ~1.18 MiB
// deflate writer and the per-request allocation count jumps from the mid-teens
// into the high thirties. Assert it stays low.
func TestGzipMiddlewarePoolSurvivesReconstruction(t *testing.T) {
	payload := gzipTestPayload()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")

	serve := func() {
		// Construct the middleware per call, exactly like RenderIndex does.
		h := GzipMiddleware(gzip.BestSpeed, inner)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		_, _ = io.Copy(io.Discard, rec.Body)
	}

	const maxAllocs = 25 // healthy steady state is ~14; a defeated pool is ~37
	got := testing.AllocsPerRun(50, serve)
	t.Logf("allocations per (construct + serve): %.0f", got)
	if got > maxAllocs {
		t.Fatalf("GzipMiddleware allocates %.0f times per request; want <= %d. "+
			"The *flate.Writer pool is likely no longer shared across middleware "+
			"reconstructions (see flateWriterPools).", got, maxAllocs)
	}
}

// BenchmarkGzipMiddleware exercises the production pattern where the middleware
// is constructed inside the per-request handler. Constructing it once up front
// would hide whether the writer pool actually survives reconstruction, which is
// exactly the regression this benchmark exists to surface.
func BenchmarkGzipMiddleware(b *testing.B) {
	payload := gzipTestPayload()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	})

	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		for pb.Next() {
			h := GzipMiddleware(gzip.BestSpeed, inner)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			_, _ = io.Copy(io.Discard, rec.Body)
		}
	})
}

// Answers that contain precompressed texts, anywhere and in any number of
// writes, decompress to what was written.
func TestGzipPrecompressed(t *testing.T) {
	saved := precompressedTexts
	defer func() { precompressedTexts = saved }()
	precompressedTexts = nil
	a := PrecompressedText(strings.Repeat("function first() { return 1 }\n", 200))
	b := PrecompressedText("<style>" + strings.Repeat("p { margin: 0 }", 90) + "</style>")

	for name, writes := range map[string][]string{
		"none":              {"plain text only"},
		"nothing":           {},
		"empty write":       {""},
		"alone":             {a},
		"in the middle":     {"<head>" + b + "<body>" + a + "</body>"},
		"other order":       {"x" + a + b + "y"},
		"twice":             {a + a + "between" + a},
		"repeats around it": {a[:900] + "|" + a + "|" + a[:900] + b[:300]},
		"cut off":           {a[:len(a)-1]},
		"across writes":     {"<head>" + a[:50], a[50:] + b, b[:10], "end" + a},
	} {
		t.Run(name, func(t *testing.T) {
			h := GzipMiddleware(gzip.BestSpeed, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				for _, s := range writes {
					if n, err := w.Write([]byte(s)); n != len(s) || err != nil {
						t.Errorf("Write: %d, %v", n, err)
					}
				}
			}))
			for range 3 { // the writer comes back from the pool
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set("Accept-Encoding", "gzip")
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				gz, err := gzip.NewReader(rec.Body)
				if err != nil {
					t.Fatal(err)
				}
				gz.Multistream(false)
				got, err := io.ReadAll(gz) // checks length and CRC too
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != strings.Join(writes, "") {
					t.Error("the answer differs from what was written")
				}
				if rec.Body.Len() != 0 {
					t.Errorf("%d bytes after the end", rec.Body.Len())
				}
			}
		})
	}
}
