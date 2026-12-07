package internal

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRealIPNetwork(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"2001:db8:1:2:3:4:5:6", "2001:db8:1:2::"},
		{"2001:db8:1:2::ffff", "2001:db8:1:2::"},
		{"2001:db8::1", "2001:db8::"},
		{"192.0.2.7", "192.0.2.7"},
		{"::ffff:192.0.2.7", "::ffff:192.0.2.7"},
		{"not-an-ip", "not-an-ip"},
		{"", ""},
	} {
		var got string
		h := RealIPNetwork(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header.Get("X-Real-IP") }))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if tc.in != "" {
			req.Header.Set("X-Real-IP", tc.in)
		}
		h.ServeHTTP(httptest.NewRecorder(), req)
		if got != tc.want {
			t.Errorf("RealIPNetwork(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
