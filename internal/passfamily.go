package internal

import (
	"net/http"
	"strings"
)

// PassFamilyHeader is set by the nginx gate to "6" for an IPv6 client.
const PassFamilyHeader = "X-Pass-Family"

// PassFamily (uss) gives an IPv6 client its own pass cookie, name + "6".
// The pass is bound to the client address, and a browser on a dual-stack
// line changes between its IPv4 and its IPv6 address whenever it opens a new
// connection.  With one cookie each change was a new challenge whose pass
// replaced the one for the other address.  Now both are kept, each still
// valid for its own address only.
//
// The rest of the server knows one cookie: on the way in name+"6" takes the
// place of name, on the way out a Set-Cookie of name becomes name+"6".  A
// client without name+"6" keeps the pass it has under name.  Without the
// header (IPv4, or an nginx tree that predates it) nothing changes.
func PassFamily(name string, next http.Handler) http.Handler {
	name6 := name + "6"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		six := r.Header.Get(PassFamilyHeader) == "6"
		r.Header.Del(PassFamilyHeader)
		if !six {
			next.ServeHTTP(w, r)
			return
		}
		if joined := strings.Join(r.Header.Values("Cookie"), "; "); joined != "" {
			r.Header.Set("Cookie", passFamilyCookies(joined, name, name6))
		}
		pw := &passFamilyWriter{ResponseWriter: w, name: name, name6: name6}
		next.ServeHTTP(pw, r)
		pw.rename() // a handler that wrote nothing: net/http sends the header
	})
}

func passFamilyCookies(header, name, name6 string) string {
	var rest []string
	var v4, v6 string
	for part := range strings.SplitSeq(header, ";") {
		part = strings.TrimSpace(part)
		switch {
		case part == "":
		case strings.HasPrefix(part, name6+"="):
			if v6 == "" {
				v6 = name + part[len(name6):]
			}
		case strings.HasPrefix(part, name+"="):
			if v4 == "" {
				v4 = part
			}
		default:
			rest = append(rest, part)
		}
	}
	if v6 == "" {
		v6 = v4
	}
	if v6 != "" {
		rest = append(rest, v6)
	}
	return strings.Join(rest, "; ")
}

type passFamilyWriter struct {
	http.ResponseWriter
	name, name6 string
	done        bool
}

func (w *passFamilyWriter) rename() {
	if w.done {
		return
	}
	w.done = true
	cookies := w.Header()["Set-Cookie"]
	for i, c := range cookies {
		if strings.HasPrefix(c, w.name+"=") {
			cookies[i] = w.name6 + c[len(w.name):]
		}
	}
}

func (w *passFamilyWriter) WriteHeader(code int) {
	if code >= 200 {
		w.rename()
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *passFamilyWriter) Write(b []byte) (int, error) {
	w.rename()
	return w.ResponseWriter.Write(b)
}

func (w *passFamilyWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
