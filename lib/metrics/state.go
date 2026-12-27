package metrics

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

const (
	// SaveInterval is how often the totals are written while Anubis runs. A
	// crash or a kill loses at most this much; a normal stop loses nothing.
	SaveInterval = time.Minute

	statePrefix = "anubis_"
	sinceName   = "anubis_metrics_since_timestamp_seconds"
	sinceHelp   = "Unix time since when the anubis_ totals have been counted, across restarts."

	maxStateSize = 64 << 20
)

// State keeps Anubis's own counters and histograms across restarts.
//
// The file holds the totals in the Prometheus text format. It is read once at
// startup and never put back into the live collectors: Gather adds it to what
// this process has counted so far. Requests therefore cost the same with and
// without a state file.
type State struct {
	path  string
	src   prometheus.Gatherer
	lg    *slog.Logger
	base  map[string]*dto.MetricFamily // read-only after OpenState
	since float64

	mu   sync.Mutex
	last []byte
}

// OpenState loads the totals in path. A missing file starts from zero. A
// damaged one is moved to path.bad and also starts from zero. Any other error
// is returned, so that a file which could not be read is never overwritten.
func OpenState(path string, src prometheus.Gatherer, lg *slog.Logger) (*State, error) {
	s := &State{
		path:  path,
		src:   src,
		lg:    lg.With("subsystem", "metrics-state"),
		base:  map[string]*dto.MetricFamily{},
		since: float64(time.Now().Unix()),
	}

	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("can't open metrics state: %w", err)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxStateSize+1))
	f.Close() //nolint:errcheck
	if err != nil {
		return nil, fmt.Errorf("can't read metrics state: %w", err)
	}

	if err := s.load(data); err != nil {
		s.lg.Warn("metrics state is damaged, counting from zero", "path", path, "moved-to", path+".bad", "err", err)
		if err := os.Rename(path, path+".bad"); err != nil {
			return nil, fmt.Errorf("can't move damaged metrics state away: %w", err)
		}
	}
	return s, nil
}

func (s *State) load(data []byte) error {
	if len(data) > maxStateSize {
		return errors.New("file is too large")
	}
	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(bytes.NewReader(data))
	if err != nil {
		return err
	}

	since := s.since
	if mf := families[sinceName]; mf.GetType() == dto.MetricType_GAUGE && len(mf.GetMetric()) == 1 {
		// A start in the future (a clock that was wrong) is not believed.
		if v := mf.GetMetric()[0].GetGauge().GetValue(); v > 0 && v < since {
			since = v
		}
	}

	base := make(map[string]*dto.MetricFamily, len(families))
	for name, mf := range families {
		if !kept(mf) {
			continue
		}
		for _, m := range mf.GetMetric() {
			if err := check(mf.GetType(), m); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		base[name] = mf
	}
	if len(base) == 0 && len(bytes.TrimSpace(data)) != 0 && families[sinceName] == nil {
		return errors.New("no totals in it")
	}

	s.base, s.since = base, since
	return nil
}

// kept reports whether a family is a running total of Anubis. Gauges and the
// numbers of the Go runtime and the process describe one process only.
func kept(mf *dto.MetricFamily) bool {
	if !strings.HasPrefix(mf.GetName(), statePrefix) {
		return false
	}
	return mf.GetType() == dto.MetricType_COUNTER || mf.GetType() == dto.MetricType_HISTOGRAM
}

func validTotal(v float64) bool {
	return v >= 0 && !math.IsInf(v, 0) // false for NaN
}

// check validates one loaded series and drops the +Inf bucket, which the
// collectors leave out too (it equals the count).
func check(typ dto.MetricType, m *dto.Metric) error {
	if typ == dto.MetricType_COUNTER {
		if !validTotal(m.GetCounter().GetValue()) {
			return errors.New("counter value out of range")
		}
		return nil
	}

	h := m.GetHistogram()
	if h == nil || !validTotal(h.GetSampleSum()) {
		return errors.New("histogram sum out of range")
	}
	h.Bucket = slices.DeleteFunc(h.Bucket, func(b *dto.Bucket) bool { return math.IsInf(b.GetUpperBound(), 1) })
	var prev uint64
	for _, b := range h.Bucket {
		if b.GetCumulativeCount() < prev {
			return errors.New("histogram buckets are not cumulative")
		}
		prev = b.GetCumulativeCount()
	}
	if h.GetSampleCount() < prev {
		return errors.New("histogram count is below its buckets")
	}
	return nil
}

// Gather implements prometheus.Gatherer: the live metrics with the saved
// totals added.
func (s *State) Gather() ([]*dto.MetricFamily, error) {
	families, err := s.src.Gather()

	seen := make(map[string]bool, len(s.base))
	for _, mf := range families {
		old := s.base[mf.GetName()]
		if old == nil {
			continue
		}
		seen[mf.GetName()] = true
		if old.GetType() == mf.GetType() {
			addFamily(mf, old)
		}
	}
	// A labelled metric has no family until its first event in this process.
	for name, old := range s.base {
		if !seen[name] {
			families = append(families, old)
		}
	}

	families = append(families, &dto.MetricFamily{
		Name:   ptr(sinceName),
		Help:   ptr(sinceHelp),
		Type:   dto.MetricType_GAUGE.Enum(),
		Metric: []*dto.Metric{{Gauge: &dto.Gauge{Value: ptr(s.since)}}},
	})
	slices.SortFunc(families, func(a, b *dto.MetricFamily) int { return strings.Compare(a.GetName(), b.GetName()) })
	return families, err
}

// addFamily adds the saved series to the live ones. Only values made by this
// Gather call are changed, never old.
func addFamily(live, old *dto.MetricFamily) {
	byLabels := make(map[string]*dto.Metric, len(live.Metric))
	for _, m := range live.Metric {
		byLabels[labelKey(m)] = m
	}
	for _, o := range old.Metric {
		m, ok := byLabels[labelKey(o)]
		if !ok {
			live.Metric = append(live.Metric, o)
			continue
		}
		if live.GetType() == dto.MetricType_COUNTER {
			m.Counter = &dto.Counter{Value: ptr(m.GetCounter().GetValue() + o.GetCounter().GetValue())}
			continue
		}
		addHistogram(m, o.GetHistogram())
	}
}

func addHistogram(m *dto.Metric, o *dto.Histogram) {
	h := m.GetHistogram()
	// Other bucket limits than before (a changed build) can't be added up.
	if !slices.EqualFunc(h.GetBucket(), o.GetBucket(), func(a, b *dto.Bucket) bool { return a.GetUpperBound() == b.GetUpperBound() }) {
		return
	}
	sum := &dto.Histogram{
		SampleCount: ptr(h.GetSampleCount() + o.GetSampleCount()),
		SampleSum:   ptr(h.GetSampleSum() + o.GetSampleSum()),
		Bucket:      make([]*dto.Bucket, len(h.Bucket)),
	}
	for i, b := range h.Bucket {
		sum.Bucket[i] = &dto.Bucket{
			UpperBound:      b.UpperBound,
			CumulativeCount: ptr(b.GetCumulativeCount() + o.Bucket[i].GetCumulativeCount()),
		}
	}
	m.Histogram = sum
}

func labelKey(m *dto.Metric) string {
	pairs := make([]string, 0, len(m.GetLabel()))
	for _, l := range m.GetLabel() {
		pairs = append(pairs, fmt.Sprintf("%q=%q", l.GetName(), l.GetValue()))
	}
	slices.Sort(pairs)
	return strings.Join(pairs, ",")
}

// Save writes the current totals. The file is replaced in one step, so a
// crash leaves the old or the new one, never half of one.
func (s *State) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	families, err := s.Gather()
	if err != nil {
		return fmt.Errorf("can't gather metrics: %w", err)
	}
	var buf bytes.Buffer
	for _, mf := range families {
		if !kept(mf) && mf.GetName() != sinceName {
			continue
		}
		if _, err := expfmt.MetricFamilyToText(&buf, mf); err != nil {
			return fmt.Errorf("can't encode metrics: %w", err)
		}
	}
	if bytes.Equal(buf.Bytes(), s.last) {
		return nil
	}

	tmp := s.path + ".new"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(buf.Bytes())
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, s.path)
	}
	if err != nil {
		os.Remove(tmp) //nolint:errcheck
		return err
	}
	s.last = buf.Bytes()
	return nil
}

// Run saves every interval until ctx ends. The caller does the last Save, once
// the server has stopped.
func (s *State) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := s.Save(); err != nil {
				s.lg.ErrorContext(ctx, "can't save metrics", "path", s.path, "err", err)
			}
		}
	}
}

func ptr[T any](v T) *T { return &v }
