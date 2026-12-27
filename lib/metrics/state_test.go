package metrics

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

type fakeProcess struct {
	st    *State
	hits  *prometheus.CounterVec
	times *prometheus.HistogramVec
	other prometheus.Counter
}

// start stands for one run of Anubis: new collectors, the same file.
func start(t *testing.T, path string, buckets ...float64) *fakeProcess {
	t.Helper()
	if buckets == nil {
		buckets = prometheus.ExponentialBucketsRange(1, math.Pow(2, 20), 20)
	}
	p := &fakeProcess{
		hits:  prometheus.NewCounterVec(prometheus.CounterOpts{Name: "anubis_hits", Help: "Hits"}, []string{"rule", "asn"}),
		times: prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "anubis_times", Help: "Times", Buckets: buckets}, []string{"method"}),
		other: prometheus.NewCounter(prometheus.CounterOpts{Name: "process_things_total", Help: "Not Anubis's"}),
	}
	reg := prometheus.NewRegistry()
	reg.MustRegister(p.hits, p.times, p.other)
	st, err := OpenState(path, reg, discardLogger())
	if err != nil {
		t.Fatalf("OpenState: %v", err)
	}
	p.st = st
	return p
}

func (p *fakeProcess) save(t *testing.T) {
	t.Helper()
	if err := p.st.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
}

func (p *fakeProcess) family(t *testing.T, name string) *dto.MetricFamily {
	t.Helper()
	mfs, err := p.st.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	var found *dto.MetricFamily
	for _, mf := range mfs {
		if mf.GetName() == name {
			if found != nil {
				t.Fatalf("%s is there twice", name)
			}
			found = mf
		}
	}
	return found
}

func (p *fakeProcess) count(t *testing.T, rule string) float64 {
	t.Helper()
	total := 0.0
	for _, m := range p.family(t, "anubis_hits").GetMetric() {
		for _, l := range m.GetLabel() {
			if l.GetName() == "rule" && l.GetValue() == rule {
				total += m.GetCounter().GetValue()
			}
		}
	}
	return total
}

func TestStateSurvivesRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.prom")
	odd := "a\"b\\c\nd é"

	p := start(t, path)
	p.hits.WithLabelValues("one", odd).Add(3)
	p.hits.WithLabelValues("two", "").Inc()
	p.times.WithLabelValues("fast").Observe(5)
	p.times.WithLabelValues("fast").Observe(1e9)
	p.other.Add(7)
	since := p.family(t, sinceName).GetMetric()[0].GetGauge().GetValue()
	p.save(t)

	// Nothing has happened yet: the old totals are there all the same.
	p = start(t, path)
	if got := p.count(t, "one"); got != 3 {
		t.Errorf("after a restart: one = %v, want 3", got)
	}
	if got := p.family(t, "process_things_total").GetMetric()[0].GetCounter().GetValue(); got != 0 {
		t.Errorf("a metric of the process was kept: %v", got)
	}
	p.save(t)

	p = start(t, path)
	p.hits.WithLabelValues("one", odd).Add(2)
	p.hits.WithLabelValues("three", "").Inc()
	p.times.WithLabelValues("fast").Observe(5)
	for range 3 { // reading or saving again must not add the old totals again
		p.save(t)
		for rule, want := range map[string]float64{"one": 5, "two": 1, "three": 1} {
			if got := p.count(t, rule); got != want {
				t.Errorf("%s = %v, want %v", rule, got, want)
			}
		}
	}

	p = start(t, path)
	h := p.family(t, "anubis_times").GetMetric()[0].GetHistogram()
	if h.GetSampleCount() != 3 || h.GetSampleSum() != 1e9+10 {
		t.Errorf("histogram count %d sum %v, want 3 and %v", h.GetSampleCount(), h.GetSampleSum(), 1e9+10)
	}
	if n := len(h.GetBucket()); n != 20 {
		t.Errorf("%d buckets, want 20", n)
	}
	if got := h.GetBucket()[19].GetCumulativeCount(); got != 2 {
		t.Errorf("last bucket %d, want 2", got)
	}
	if got := p.family(t, sinceName).GetMetric()[0].GetGauge().GetValue(); got != since {
		t.Errorf("since = %v, want %v", got, since)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, err %v, want 0600", fi.Mode(), err)
	}
}

func TestStateDamagedFile(t *testing.T) {
	for name, body := range map[string]string{
		"cut off":      "# TYPE anubis_hits counter\nanubis_hits{rule=\"on",
		"binary":       "\x00\x01\x02",
		"no totals":    "hello 1\n",
		"negative":     "# TYPE anubis_hits counter\nanubis_hits{rule=\"one\",asn=\"\"} -4\n",
		"not a number": "# TYPE anubis_hits counter\nanubis_hits{rule=\"one\",asn=\"\"} NaN\n",
		"buckets": "# TYPE anubis_times histogram\nanubis_times_bucket{method=\"fast\",le=\"1\"} 5\n" +
			"anubis_times_bucket{method=\"fast\",le=\"2\"} 3\nanubis_times_sum{method=\"fast\"} 5\nanubis_times_count{method=\"fast\"} 5\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "metrics.prom")
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			p := start(t, path)
			p.hits.WithLabelValues("one", "").Inc()
			if got := p.count(t, "one"); got != 1 {
				t.Errorf("one = %v, want 1", got)
			}
			p.save(t)
			if got, err := os.ReadFile(path + ".bad"); err != nil || string(got) != body {
				t.Errorf("the damaged file was not kept: %q, %v", got, err)
			}
			if got := start(t, path).count(t, "one"); got != 1 {
				t.Errorf("one = %v after a restart, want 1", got)
			}
		})
	}
}

func TestStateUnreadableFileIsLeftAlone(t *testing.T) {
	path := t.TempDir() // a directory opens but can't be read
	if _, err := OpenState(path, prometheus.NewRegistry(), discardLogger()); err == nil {
		t.Fatal("wanted an error")
	}
	if _, err := os.Stat(path + ".bad"); err == nil {
		t.Error("it was moved away")
	}
}

func TestStateChangedMetrics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.prom")
	p := start(t, path)
	p.times.WithLabelValues("fast").Observe(5)
	p.save(t)

	p = start(t, path, 1, 10, 100) // other bucket limits
	p.times.WithLabelValues("fast").Observe(5)
	if got := p.family(t, "anubis_times").GetMetric()[0].GetHistogram().GetSampleCount(); got != 1 {
		t.Errorf("count = %d, want 1", got)
	}

	// The same name with another type now.
	body := "# TYPE anubis_hits histogram\nanubis_hits_bucket{le=\"+Inf\"} 1\nanubis_hits_sum 1\nanubis_hits_count 1\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	p = start(t, path)
	p.hits.WithLabelValues("one", "").Inc()
	if got := p.count(t, "one"); got != 1 {
		t.Errorf("one = %v, want 1", got)
	}
}

func TestStateSkipsUnchangedAndKeepsOldFileOnError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.prom")
	p := start(t, path)
	p.hits.WithLabelValues("one", "").Inc()
	p.save(t)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	p.save(t)
	if _, err := os.Stat(path); err == nil {
		t.Error("written again without a change")
	}
	p.hits.WithLabelValues("one", "").Inc()
	p.save(t)

	if err := os.Mkdir(path+".new", 0o700); err != nil { // the write can't start
		t.Fatal(err)
	}
	p.hits.WithLabelValues("one", "").Inc()
	if err := p.st.Save(); err == nil {
		t.Error("wanted an error")
	}
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), `rule="one"} 2`) {
		t.Errorf("the old file is gone: %q", got)
	}
}

func TestStateConcurrentUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.prom")
	p := start(t, path)
	p.hits.WithLabelValues("one", "").Add(100)
	p.times.WithLabelValues("fast").Observe(5)
	p.save(t)

	p = start(t, path)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				p.hits.WithLabelValues("one", "").Inc()
				p.times.WithLabelValues("fast").Observe(5)
				if _, err := p.st.Gather(); err != nil {
					t.Error(err)
				}
				if err := p.st.Save(); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if got := start(t, path).count(t, "one"); got != 300 {
		t.Errorf("one = %v, want 300", got)
	}
}
