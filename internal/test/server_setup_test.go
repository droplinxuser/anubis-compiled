package test

import (
	"net/http"
	"testing"
)

func TestIntegrationServerLoadsDefaultPolicy(t *testing.T) {
	server := spawnAnubisWithPolicy(t, "", "", "")
	request, err := http.NewRequest(http.MethodGet, server+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Real-IP", "127.0.0.1")
	request.Header.Set("User-Agent", "Sephiroth")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	// uss: the embedded policy (data/botPolicies.yaml) challenges every
	// request it is asked about, with status 429.
	if response.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 (challenge)", response.StatusCode)
	}
}
