package sandbox

import (
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// Sampler collects cross-platform runtime/process memory and CPU telemetry samples.
type Sampler struct {
	mu       sync.RWMutex
	interval time.Duration
	samples  []types.TelemetrySample
	limitMB  float64
	maxCap   int
	peakRSS  float64
}

// NewSampler creates a telemetry sampler with the given polling interval and memory limit (MB).
func NewSampler(interval time.Duration, limitMB float64) *Sampler {
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}
	if limitMB <= 0 {
		limitMB = 512
	}
	return &Sampler{
		interval: interval,
		limitMB:  limitMB,
		maxCap:   1024,
	}
}

// SampleNow captures a single cross-platform memory/CPU snapshot using Go runtime stats.
func (s *Sampler) SampleNow(stepIndex int) types.TelemetrySample {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	rssMB := float64(ms.Sys) / (1024 * 1024)
	if rssMB < 1 {
		rssMB = float64(ms.Alloc) / (1024 * 1024)
	}
	sample := types.TelemetrySample{
		StepIndex:     stepIndex,
		Timestamp:     time.Now().UTC(),
		RSSMB:         round2(rssMB),
		CgroupCurrent: round2(rssMB),
		CgroupLimit:   s.limitMB,
		CPUPercent:    estimateCPUPct(ms.NumGC),
	}
	s.mu.Lock()
	if rssMB > s.peakRSS {
		s.peakRSS = rssMB
	}
	if len(s.samples) >= s.maxCap {
		s.samples = append([]types.TelemetrySample(nil), s.samples[1:]...)
	}
	s.samples = append(s.samples, sample)
	s.mu.Unlock()
	return sample
}

// Start polls SampleNow until ctx is cancelled.
func (s *Sampler) Start(ctx context.Context, stepIndex int) {
	s.SampleNow(stepIndex)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.SampleNow(stepIndex)
		}
	}
}

// Samples returns a snapshot copy of all collected telemetry samples.
func (s *Sampler) Samples() []types.TelemetrySample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make([]types.TelemetrySample, len(s.samples))
	copy(cp, s.samples)
	return cp
}

// PeakRSSMB returns the highest observed RSS memory value in MiB.
func (s *Sampler) PeakRSSMB() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return round2(s.peakRSS)
}

func estimateCPUPct(numGC uint32) float64 {
	base := float64(runtime.NumGoroutine()) * 2.5
	if numGC > 0 {
		base += float64(numGC%10) * 1.2
	}
	if base > 100 {
		return 100
	}
	return round2(base)
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
