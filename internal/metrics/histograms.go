package metrics

import (
	"math"
	"sort"
	"sync"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Default OTel gen_ai explicit histogram bucket boundaries.
var (
	DurationBucketsSec = []float64{0.01, 0.02, 0.04, 0.08, 0.16, 0.32, 0.64, 1.28, 2.56, 5.12, 10.24, 20.48, 40.96, 81.92}
	TokenBuckets       = []float64{1, 4, 16, 64, 256, 1024, 4096, 16384, 65536, 262144}
)

// HistogramSnapshot is a serializable view of an explicit-bucket histogram.
type HistogramSnapshot struct {
	Name    string    `json:"name"`
	Unit    string    `json:"unit"`
	Count   int64     `json:"count"`
	Sum     float64   `json:"sum"`
	Min     float64   `json:"min"`
	Max     float64   `json:"max"`
	P50     float64   `json:"p50"`
	P95     float64   `json:"p95"`
	P99     float64   `json:"p99"`
	Buckets []float64 `json:"buckets"`
	Counts  []int64   `json:"counts"`
}

// Histogram is a concurrency-safe explicit-bucket histogram.
type Histogram struct {
	mu      sync.RWMutex
	name    string
	unit    string
	buckets []float64
	counts  []int64
	samples []float64
	count   int64
	sum     float64
	min     float64
	max     float64
}

// NewHistogram constructs an explicit-bucket histogram with sorted bounds.
func NewHistogram(name, unit string, bounds []float64) *Histogram {
	b := make([]float64, len(bounds))
	copy(b, bounds)
	sort.Float64s(b)
	return &Histogram{
		name:    name,
		unit:    unit,
		buckets: b,
		counts:  make([]int64, len(b)+1),
		min:     math.Inf(1),
		max:     math.Inf(-1),
	}
}

// Record adds one observation to the histogram.
func (h *Histogram) Record(val float64) {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.count++
	h.sum += val
	if val < h.min {
		h.min = val
	}
	if val > h.max {
		h.max = val
	}
	idx := sort.SearchFloat64s(h.buckets, val)
	h.counts[idx]++
	if len(h.samples) < 4096 {
		h.samples = append(h.samples, val)
	}
}

// Snapshot returns summary quantiles and bucket counts.
func (h *Histogram) Snapshot() HistogramSnapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	counts := make([]int64, len(h.counts))
	copy(counts, h.counts)
	buckets := make([]float64, len(h.buckets))
	copy(buckets, h.buckets)
	minVal, maxVal := h.min, h.max
	if h.count == 0 {
		minVal, maxVal = 0, 0
	}
	return HistogramSnapshot{
		Name:    h.name,
		Unit:    h.unit,
		Count:   h.count,
		Sum:     h.sum,
		Min:     minVal,
		Max:     maxVal,
		P50:     percentile(h.samples, 0.50),
		P95:     percentile(h.samples, 0.95),
		P99:     percentile(h.samples, 0.99),
		Buckets: buckets,
		Counts:  counts,
	}
}

// Registry aggregates all 2026 OTel gen_ai.* histograms.
type Registry struct {
	ClientOpDuration *Histogram
	ClientTokenUsage *Histogram
	ExecuteToolDur   *Histogram
}

// NewRegistry creates a new metrics Registry initialized with 2026 gen_ai.* buckets.
func NewRegistry() *Registry {
	return &Registry{
		ClientOpDuration: NewHistogram(otel.MetricClientOperationDuration, "s", DurationBucketsSec),
		ClientTokenUsage: NewHistogram(otel.MetricClientTokenUsage, "{token}", TokenBuckets),
		ExecuteToolDur:   NewHistogram(otel.MetricExecuteToolDuration, "s", DurationBucketsSec),
	}
}

// RecordChat records latency (ms) and token usage for a chat/LLM span.
func (r *Registry) RecordChat(durationMS float64, inputTokens, outputTokens int) {
	r.ClientOpDuration.Record(durationMS / 1000.0)
	if inputTokens > 0 {
		r.ClientTokenUsage.Record(float64(inputTokens))
	}
	if outputTokens > 0 {
		r.ClientTokenUsage.Record(float64(outputTokens))
	}
}

// RecordTool records execution latency (ms) for an execute_tool span.
func (r *Registry) RecordTool(durationMS float64) {
	r.ExecuteToolDur.Record(durationMS / 1000.0)
}

// Snapshots returns all histogram snapshots keyed by metric name.
func (r *Registry) Snapshots() map[string]HistogramSnapshot {
	return map[string]HistogramSnapshot{
		otel.MetricClientOperationDuration: r.ClientOpDuration.Snapshot(),
		otel.MetricClientTokenUsage:        r.ClientTokenUsage.Snapshot(),
		otel.MetricExecuteToolDuration:     r.ExecuteToolDur.Snapshot(),
	}
}

func percentile(vals []float64, p float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	if len(cp) == 1 {
		return cp[0]
	}
	rank := p * float64(len(cp)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return cp[lo]
	}
	frac := rank - float64(lo)
	return cp[lo] + frac*(cp[hi]-cp[lo])
}
