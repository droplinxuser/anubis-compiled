package lib

import (
	"hash/fnv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// uss: signs of an automated browser among the clients that solved the
// challenge (web/js/lib/signals.ts).  They are counted, never acted on: the
// numbers are to show what a later rule could rely on.  Everything the browser
// reports can be forged, so a low count proves nothing.  Only totals are kept,
// no address, user agent or other trace of a visitor.
var (
	solverClass = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "anubis_solver_class_total",
		Help: "Solved challenges by what the browser reported: clean, suspect (a sign of automation) or no_report (our script did not run)",
	}, []string{"class", "system"})

	solverSignals = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "anubis_solver_signals_total",
		Help: "Signs of automation seen on solved challenges; one solve can show several",
	}, []string{"signal"})

	solverOffset = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "anubis_solver_utc_offset_total",
		Help: "Solved challenges by the hours the browser's clock is ahead of UTC",
	}, []string{"hours"})
)

type signal struct {
	name string
	// suspect: no normal browser shows it.  The others also occur on real
	// devices and are only counted.
	suspect bool
}

var reportedSignals = map[rune]signal{
	'w': {"webdriver", true},            // navigator.webdriver is set
	'l': {"no_languages", true},         // the browser names no language
	'm': {"phone_without_touch", false}, // a phone's user agent, no touch screen; older Firefox with resistFingerprinting too
	's': {"hidden_linux", true},         // a Linux PC or server that names another system
	'd': {"phone_as_desktop", false},    // a phone or tablet in desktop mode
	'p': {"platform_differs", true},     // navigator.platform contradicts the user agent in another way
	'y': {"no_layout", true},            // the page has no width: nothing is laid out
	'z': {"no_window", false},           // no outer window size; some in-app browsers too
	'x': {"report_failed", false},       // the script could not read the browser
}

// countSolver adds one solved challenge to the totals.
func countSolver(r *http.Request, chall *challenge.Challenge, now time.Time) {
	ua := r.Header.Get("User-Agent")
	class, signals, offset := judgeSolver(ua, r.FormValue("sig"))

	// The challenge cannot have been worked on for longer than it exists.
	if ms, err := challenge.ParseElapsedTime(r.FormValue("elapsedTime")); err == nil &&
		time.Duration(ms)*time.Millisecond > now.Sub(chall.IssuedAt)+time.Second {
		signals = append(signals, "impossible_time")
		if class == "clean" {
			class = "suspect"
		}
	}

	solverClass.WithLabelValues(class, systemOf(ua)).Inc()
	for _, name := range signals {
		solverSignals.WithLabelValues(name).Inc()
	}
	if offset != "" {
		solverOffset.WithLabelValues(offset).Inc()
	}
}

// judgeSolver reads a report (the format is in web/js/lib/signals.ts).  The
// report comes from the client: every label it can lead to is a fixed name.
func judgeSolver(ua, report string) (class string, signals []string, offset string) {
	suspect := false
	if strings.Contains(strings.ToLower(ua), "headless") {
		signals, suspect = append(signals, "headless_name"), true
	}
	if report == "" {
		return "no_report", signals, ""
	}

	parts := strings.Split(report, ".")
	if len(parts) != 4 || parts[0] != "1" || len(report) > 64 {
		return "suspect", append(signals, "malformed_report"), ""
	}

	seen := map[rune]bool{}
	for _, letter := range parts[1] {
		s, ok := reportedSignals[letter]
		if !ok || seen[letter] {
			return "suspect", []string{"malformed_report"}, ""
		}
		seen[letter] = true
		signals = append(signals, s.name)
		suspect = suspect || s.suspect
	}
	if seen['x'] {
		return "suspect", signals, ""
	}

	// Firefox with resistFingerprinting before 140 (and Tor Browser built on it)
	// names itself differently in the header on purpose.
	if isASCII(ua) && !strings.Contains(ua, "(Windows NT 10.0; rv:") {
		h := fnv.New32a()
		h.Write([]byte(ua)) //nolint:errcheck
		if parts[2] != strconv.FormatUint(uint64(h.Sum32()), 16) {
			signals, suspect = append(signals, "user_agent_differs"), true
		}
	}

	if minutes, err := strconv.Atoi(parts[3]); err == nil && minutes >= -12*60 && minutes <= 14*60 {
		// Whole hours, rounded down: India's 5:30 counts as 5.
		hours := minutes / 60
		if minutes%60 < 0 {
			hours--
		}
		offset = strconv.Itoa(hours)
	} else {
		signals, suspect = append(signals, "malformed_report"), true
	}

	if suspect {
		return "suspect", signals, offset
	}
	return "clean", signals, offset
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// systemOf names the system a user agent claims.
func systemOf(ua string) string {
	for _, s := range []struct{ token, name string }{
		{"Windows", "windows"},
		{"iPhone", "ios"},
		{"iPad", "ios"},
		{"Android", "android"},
		{"Macintosh", "mac"},
		{"CrOS", "chromeos"},
		{"Linux", "linux"},
	} {
		if strings.Contains(ua, s.token) {
			return s.name
		}
	}
	return "other"
}
