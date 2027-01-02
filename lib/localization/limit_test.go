package localization

import (
	"strings"
	"testing"
)

func TestFirstLanguages(t *testing.T) {
	long := "sw-TZ,sw;q=0.9,en;q=0.8," + strings.Repeat("da,", 10000)
	for in, want := range map[string]string{
		"":                          "",
		"sw-TZ,sw;q=0.9,en;q=0.8":   "sw-TZ,sw;q=0.9,en;q=0.8",
		strings.Repeat("a", 5000):   "",
		strings.Repeat("da,", 9000): strings.Repeat("da,", 66)[:197],
	} {
		if got := firstLanguages(in); got != want {
			t.Errorf("%.30q: got %q, wanted %q", in, got, want)
		}
	}
	if got := firstLanguages(long); len(got) > 200 || !strings.HasPrefix(got, "sw-TZ,sw;q=0.9,en;q=0.8,da") {
		t.Errorf("the first languages are lost: %q", got)
	}
}
