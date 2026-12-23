package proxy

import (
	"context"
	"sync"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// PaceController governs frame/step timing during deterministic replay.
type PaceController struct {
	mu       sync.RWMutex
	mode     types.ReplayPace
	gate     chan struct{}
	maxWait  time.Duration
	released int64
}

// NewPaceController constructs a PaceController for instant, realtime, or step-gated replay.
func NewPaceController(mode types.ReplayPace) *PaceController {
	if mode == "" {
		mode = types.PaceInstant
	}
	return &PaceController{
		mode:    mode,
		gate:    make(chan struct{}, 64),
		maxWait: 2 * time.Second,
	}
}

// Mode returns the active ReplayPace.
func (pc *PaceController) Mode() types.ReplayPace {
	pc.mu.RLock()
	defer pc.mu.RUnlock()
	return pc.mode
}

// SetMode switches the pacing mode dynamically.
func (pc *PaceController) SetMode(mode types.ReplayPace) {
	pc.mu.Lock()
	pc.mode = mode
	pc.mu.Unlock()
}

// SetMaxRealtimeWait caps per-frame sleep in realtime mode.
func (pc *PaceController) SetMaxRealtimeWait(d time.Duration) {
	pc.mu.Lock()
	pc.maxWait = d
	pc.mu.Unlock()
}

// ReleaseNext allows one waiting step/frame to advance in step-gated mode.
func (pc *PaceController) ReleaseNext() {
	select {
	case pc.gate <- struct{}{}:
	default:
	}
}

// Wait blocks according to the active pace mode until ctx cancels or pacing permits progression.
func (pc *PaceController) Wait(ctx context.Context, deltaMS int64) error {
	pc.mu.RLock()
	mode := pc.mode
	maxWait := pc.maxWait
	pc.mu.RUnlock()

	switch mode {
	case types.PaceInstant:
		pc.mu.Lock()
		pc.released++
		pc.mu.Unlock()
		return ctx.Err()
	case types.PaceRealtime:
		if deltaMS <= 0 {
			return ctx.Err()
		}
		d := time.Duration(deltaMS) * time.Millisecond
		if maxWait > 0 && d > maxWait {
			d = maxWait
		}
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			pc.mu.Lock()
			pc.released++
			pc.mu.Unlock()
			return nil
		}
	case types.PaceStepGated:
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-pc.gate:
			pc.mu.Lock()
			pc.released++
			pc.mu.Unlock()
			return nil
		}
	default:
		return ctx.Err()
	}
}
