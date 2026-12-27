package metrics

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

// systemdUnitsDir holds one link per running unit, made when the unit starts
// and removed when it stops; a reload leaves it alone. Any user may look at
// it, so Anubis needs no access to other processes.
const systemdUnitsDir = "/run/systemd/units"

const unitLinkPrefix = "invocation:"

// Uptime reports since when systemd units and the host have been running. It
// looks only when the metrics are read.
type Uptime struct {
	dir      string
	patterns []string
	unit     *prometheus.Desc
	boot     *prometheus.Desc
}

// NewUptime takes unit names separated by spaces. A name may hold the
// wildcards of filepath.Match, e.g. "php*-fpm.service".
func NewUptime(units string) (*Uptime, error) {
	u := &Uptime{
		dir:      systemdUnitsDir,
		patterns: strings.Fields(units),
		unit: prometheus.NewDesc("anubis_unit_start_time_seconds",
			"Unix time when a systemd unit was started. A stopped unit is left out.", []string{"unit"}, nil),
		boot: prometheus.NewDesc("anubis_host_boot_time_seconds",
			"Unix time when the operating system was started.", nil, nil),
	}
	for _, p := range u.patterns {
		if _, err := filepath.Match(p, ""); err != nil || strings.ContainsRune(p, '/') {
			return nil, fmt.Errorf("%q is not a unit name", p)
		}
	}
	return u, nil
}

// Describe implements prometheus.Collector.
func (u *Uptime) Describe(ch chan<- *prometheus.Desc) {
	ch <- u.unit
	ch <- u.boot
}

// Collect implements prometheus.Collector.
func (u *Uptime) Collect(ch chan<- prometheus.Metric) {
	seen := map[string]bool{}
	for _, p := range u.patterns {
		links, _ := filepath.Glob(filepath.Join(u.dir, unitLinkPrefix+p)) // the pattern was checked
		for _, link := range links {
			name := strings.TrimPrefix(filepath.Base(link), unitLinkPrefix)
			fi, err := os.Lstat(link)
			if err != nil || seen[name] {
				continue
			}
			seen[name] = true
			ch <- prometheus.MustNewConstMetric(u.unit, prometheus.GaugeValue, float64(fi.ModTime().Unix()), name)
		}
	}
	if t, ok := bootTime(); ok {
		ch <- prometheus.MustNewConstMetric(u.boot, prometheus.GaugeValue, float64(t.Unix()))
	}
}
