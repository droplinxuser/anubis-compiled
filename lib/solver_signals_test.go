package lib

import (
	"fmt"
	"hash/fnv"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis/lib/challenge"
	dto "github.com/prometheus/client_model/go"
)

func uaHash(ua string) string {
	h := fnv.New32a()
	h.Write([]byte(ua)) //nolint:errcheck
	return fmt.Sprintf("%x", h.Sum32())
}

func TestJudgeSolver(t *testing.T) {
	const ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/159.0.0.0 Safari/537.36"
	ok := uaHash(ua)
	for _, tt := range []struct {
		name, ua, report, class, offset string
		signals                         []string
	}{
		{"normal browser", ua, "1.." + ok + ".480", "clean", "8", nil},
		{"half hours round down", ua, "1.." + ok + ".330", "clean", "5", nil},
		{"west of UTC, half hour", ua, "1.." + ok + ".-210", "clean", "-4", nil},
		{"UTC", ua, "1.." + ok + ".0", "clean", "0", nil},
		{"our script did not run", ua, "", "no_report", "", nil},
		{"automated", ua, "1.w." + ok + ".0", "suspect", "0", []string{"webdriver"}},
		{"weak sign alone", ua, "1.z." + ok + ".480", "clean", "8", []string{"no_window"}},
		{"Linux server naming Windows", ua, "1.s." + ok + ".0", "suspect", "0", []string{"hidden_linux"}},
		{"phone in desktop mode", ua, "1.d." + ok + ".480", "clean", "8", []string{"phone_as_desktop"}},
		{"automated phone in desktop mode", ua, "1.wd." + ok + ".480", "suspect", "8", []string{"webdriver", "phone_as_desktop"}},
		{"several", ua, "1.lmpy." + ok + ".480", "suspect", "8", []string{"no_languages", "phone_without_touch", "platform_differs", "no_layout"}},
		{"another user agent", ua, "1..12345678.480", "suspect", "8", []string{"user_agent_differs"}},
		{"Firefox hiding its system", "Mozilla/5.0 (Windows NT 10.0; rv:128.0) Gecko/20100101 Firefox/128.0", "1..12345678.0", "clean", "0", nil},
		{"weak phone sign alone", ua, "1.m." + ok + ".480", "clean", "8", []string{"phone_without_touch"}},
		{"headless", "HeadlessChrome/159", "1.." + uaHash("HeadlessChrome/159") + ".0", "suspect", "0", []string{"headless_name"}},
		{"script could not look", ua, "1.x..", "suspect", "", []string{"report_failed"}},
		{"user agent outside ASCII", "Brówser", "1..1.60", "clean", "1", nil},
		{"unknown letter", ua, "1.q." + ok + ".480", "suspect", "", []string{"malformed_report"}},
		{"repeated letter", ua, "1.ww." + ok + ".480", "suspect", "", []string{"malformed_report"}},
		{"other version", ua, "2.." + ok + ".480", "suspect", "", []string{"malformed_report"}},
		{"offset out of range", ua, "1.." + ok + ".999999", "suspect", "", []string{"malformed_report"}},
		{"too long", ua, "1.." + strings.Repeat("a", 80) + ".0", "suspect", "", []string{"malformed_report"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			class, signals, offset := judgeSolver(tt.ua, tt.report)
			if class != tt.class || offset != tt.offset || !slices.Equal(signals, tt.signals) {
				t.Errorf("got %s %q %v, wanted %s %q %v", class, offset, signals, tt.class, tt.offset, tt.signals)
			}
		})
	}
}

func TestCountSolver(t *testing.T) {
	now := time.Now()
	chall := &challenge.Challenge{IssuedAt: now.Add(-3 * time.Second)}
	count := func(elapsed string) {
		r := httptest.NewRequest("GET", "/?"+url.Values{"elapsedTime": {elapsed}, "sig": {"1.." + uaHash("X Android") + ".480"}}.Encode(), nil)
		r.Header.Set("User-Agent", "X Android")
		countSolver(r, chall, now)
	}
	value := func(class string) float64 {
		var m dto.Metric
		if err := solverClass.WithLabelValues(class, "android").Write(&m); err != nil {
			t.Fatal(err)
		}
		return m.GetCounter().GetValue()
	}

	clean, suspect := value("clean"), value("suspect")
	count("2500")
	if value("clean") != clean+1 || value("suspect") != suspect {
		t.Error("a normal solve is not counted as clean")
	}
	count("60000")
	if value("clean") != clean+1 || value("suspect") != suspect+1 {
		t.Error("a solve longer than the challenge exists is not counted as suspect")
	}
}

func TestSystemOf(t *testing.T) {
	for ua, want := range map[string]string{
		"Mozilla/5.0 (Linux; Android 10; K)":               "android",
		"Mozilla/5.0 (X11; Linux x86_64)":                  "linux",
		"Mozilla/5.0 (X11; CrOS x86_64 14541.0.0)":         "chromeos",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac": "ios",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)":  "mac",
		"curl/8": "other",
	} {
		if got := systemOf(ua); got != want {
			t.Errorf("%q: got %s, wanted %s", ua, got, want)
		}
	}
}
