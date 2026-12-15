package lib

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/internal"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/store"
)

type spendFailureStore struct{ store.Interface }

func (s spendFailureStore) Set(ctx context.Context, key string, value []byte, expiry time.Duration) error {
	var c challenge.Challenge
	if json.Unmarshal(value, &c) == nil && c.Spent {
		return store.ErrCantEncode
	}
	return s.Interface.Set(ctx, key, value, expiry)
}

func TestChallengeSpendIsExclusive(t *testing.T) {
	srv := spawnAnubis(t, Options{Next: http.NewServeMux(), Policy: loadPolicies(t, "testdata/zero_difficulty.yaml", 0)})
	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	t.Cleanup(ts.Close)
	c := makeChallenge(t, ts, httpClient(t))
	j := store.JSON[challenge.Challenge]{Underlying: srv.store}
	stored, err := j.Get(t.Context(), "challenge:"+c.ID)
	if err != nil {
		t.Fatal(err)
	}
	var accepted atomic.Int32
	var wg sync.WaitGroup
	gate := make(chan struct{})
	for range 32 {
		wg.Go(func() {
			<-gate
			req := httptest.NewRequest("GET", "/?redir=/&id="+c.ID+"&nonce=0&elapsedTime=1&response="+internal.SHA256sum(stored.RandomData+"0"), nil)
			req.Header.Set("X-Real-IP", "192.0.2.1")
			req.Header.Set("User-Agent", "Mozilla/5.0")
			req.AddCookie(&http.Cookie{Name: srv.cookieName(anubis.TestCookieName), Value: c.ID})
			rec := httptest.NewRecorder()
			srv.PassChallenge(rec, req)
			if authCookie(srv, rec.Result()) != nil {
				accepted.Add(1)
			}
		})
	}
	close(gate)
	wg.Wait()
	if got := accepted.Load(); got != 1 {
		t.Fatalf("challenge minted %d cookies", got)
	}
}

func TestChallengeSpendWriteFailureRejectsClearance(t *testing.T) {
	srv := spawnAnubis(t, Options{Next: http.NewServeMux(), Policy: loadPolicies(t, "testdata/zero_difficulty.yaml", 0)})
	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	t.Cleanup(ts.Close)
	cli := httpClient(t)
	c := makeChallenge(t, ts, cli)
	srv.store = spendFailureStore{srv.store}
	resp := handleChallengeZeroDifficulty(t, ts, cli, c)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 400 || authCookie(srv, resp) != nil {
		t.Fatalf("failed spend accepted: %d", resp.StatusCode)
	}
}

// uss: a second tab answering the challenge another tab already spent, or a
// challenge the store no longer holds, is sent back to its page (302, no
// cookie) instead of the double_spend / getChallenge error page.
func TestSpentOrUnknownChallengeReloadsPage(t *testing.T) {
	srv := spawnAnubis(t, Options{Next: http.NewServeMux(), Policy: loadPolicies(t, "testdata/zero_difficulty.yaml", 0)})
	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	t.Cleanup(ts.Close)
	c := makeChallenge(t, ts, httpClient(t))
	j := store.JSON[challenge.Challenge]{Underlying: srv.store}
	stored, err := j.Get(t.Context(), "challenge:"+c.ID)
	if err != nil {
		t.Fatal(err)
	}
	pass := func(id string) *http.Response {
		req := httptest.NewRequest("GET", "/?redir=/thread/1&id="+id+"&nonce=0&elapsedTime=1&response="+internal.SHA256sum(stored.RandomData+"0"), nil)
		req.Header.Set("X-Real-IP", "192.0.2.1")
		req.Header.Set("User-Agent", "Mozilla/5.0")
		req.AddCookie(&http.Cookie{Name: srv.cookieName(anubis.TestCookieName), Value: id})
		rec := httptest.NewRecorder()
		srv.PassChallenge(rec, req)
		return rec.Result()
	}
	if first := pass(c.ID); authCookie(srv, first) == nil {
		t.Fatalf("first answer not accepted: %d", first.StatusCode)
	}
	for name, id := range map[string]string{"spent": c.ID, "unknown": "00000000-0000-7000-8000-000000000000"} {
		resp := pass(id)
		if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/thread/1" || authCookie(srv, resp) != nil {
			t.Fatalf("%s challenge: status %d, location %q, cookie %v", name, resp.StatusCode, resp.Header.Get("Location"), authCookie(srv, resp) != nil)
		}
		if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("%s challenge: Cache-Control %q", name, cc)
		}
	}
}
