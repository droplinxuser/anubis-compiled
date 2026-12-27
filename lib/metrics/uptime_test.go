package metrics

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestUptime(t *testing.T) {
	u, err := NewUptime("nginx.service  php*-fpm.service nginx.* missing.service")
	if err != nil {
		t.Fatal(err)
	}
	u.dir = t.TempDir()
	for _, name := range []string{"nginx.service", "php8.5-fpm.service", "ssh.service"} {
		// The link points nowhere, like systemd's.
		if err := os.Symlink("0123456789abcdef", filepath.Join(u.dir, unitLinkPrefix+name)); err != nil {
			t.Skip(err)
		}
	}
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(u)
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{}
	now := float64(time.Now().Unix())
	for _, mf := range mfs {
		for _, m := range mf.GetMetric() {
			v := m.GetGauge().GetValue()
			if strings.HasSuffix(mf.GetName(), "boot_time_seconds") {
				got["host"] = true
				if v <= 0 || v > now {
					t.Errorf("boot time %v, now %v", v, now)
				}
				continue
			}
			got[m.GetLabel()[0].GetValue()] = true
			if v < now-60 || v > now+1 {
				t.Errorf("start time %v, now %v", v, now)
			}
		}
	}
	want := map[string]bool{"nginx.service": true, "php8.5-fpm.service": true}
	if runtime.GOOS == "linux" {
		want["host"] = true
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUptimeBadNames(t *testing.T) {
	for _, units := range []string{"../x.service", "a[.service"} {
		if _, err := NewUptime(units); err == nil {
			t.Errorf("%q was accepted", units)
		}
	}
}
