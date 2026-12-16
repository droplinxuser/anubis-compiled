package internal

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPassFamilyRequest(t *testing.T) {
	for _, tc := range []struct{ name, family, in, want string }{
		{"IPv4 is untouched", "", "a=1; p-auth=four; p-auth6=six", "a=1; p-auth=four; p-auth6=six"},
		{"an unknown value is IPv4", "4", "p-auth=four; p-auth6=six", "p-auth=four; p-auth6=six"},
		{"IPv6 uses its own pass", "6", "a=1; p-auth=four; p-auth6=six; b=2", "a=1; b=2; p-auth=six"},
		{"order does not matter", "6", "p-auth6=six; p-auth=four", "p-auth=six"},
		{"IPv6 without its own pass keeps the other", "6", "a=1;p-auth=old", "a=1; p-auth=old"},
		{"no pass", "6", "a=1", "a=1"},
		{"a longer name is another cookie", "6", "p-auth66=x; xp-auth6=y", "p-auth66=x; xp-auth6=y"},
		{"an equals sign in the value", "6", "p-auth6=a.b==", "p-auth=a.b=="},
		{"no cookies", "6", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got, fam string
			h := PassFamily("p-auth", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got, fam = r.Header.Get("Cookie"), r.Header.Get(PassFamilyHeader)
			}))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.family != "" {
				req.Header.Set(PassFamilyHeader, tc.family)
			}
			if tc.in != "" {
				req.Header.Set("Cookie", tc.in)
			}
			h.ServeHTTP(httptest.NewRecorder(), req)
			if got != tc.want {
				t.Errorf("Cookie = %q, want %q", got, tc.want)
			}
			if fam != "" {
				t.Errorf("%s reached the server: %q", PassFamilyHeader, fam)
			}
		})
	}
}

func TestPassFamilyRequestSplitHeader(t *testing.T) {
	var got []string
	h := PassFamily("p-auth", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header.Values("Cookie") }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(PassFamilyHeader, "6")
	req.Header.Add("Cookie", "p-auth=four")
	req.Header.Add("Cookie", "p-auth6=six")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if len(got) != 1 || got[0] != "p-auth=six" {
		t.Errorf("Cookie = %q", got)
	}
}

func TestPassFamilyResponse(t *testing.T) {
	for _, finish := range []struct {
		name string
		do   func(http.ResponseWriter)
	}{
		{"redirect", func(w http.ResponseWriter) { w.WriteHeader(http.StatusFound) }},
		{"body only", func(w http.ResponseWriter) { _, _ = w.Write([]byte("x")) }},
		{"nothing written", func(http.ResponseWriter) {}},
	} {
		for family, want := range map[string]string{"": "p-auth=v", "6": "p-auth6=v"} {
			t.Run(finish.name+"/"+family, func(t *testing.T) {
				h := PassFamily("p-auth", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					http.SetCookie(w, &http.Cookie{Name: "p-auth", Value: "v", Path: "/"})
					http.SetCookie(w, &http.Cookie{Name: "p-cookie-verification", Value: "id"})
					finish.do(w)
				}))
				srv := httptest.NewServer(h)
				defer srv.Close()
				req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
				if family != "" {
					req.Header.Set(PassFamilyHeader, family)
				}
				resp, err := http.DefaultTransport.RoundTrip(req)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				got := resp.Header.Values("Set-Cookie")
				if len(got) != 2 || !strings.HasPrefix(got[0], want+";") || got[1] != "p-cookie-verification=id" {
					t.Errorf("Set-Cookie = %q, want %q first", got, want)
				}
			})
		}
	}
}
