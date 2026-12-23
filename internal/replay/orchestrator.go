package replay

import (
	"context"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/proxy"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ReplayStepObserver receives live progress for each step during deterministic replay.
type ReplayStepObserver func(step types.Step, idx, total int)

// ReplayOptions configures a deterministic step-by-step replay run.
type ReplayOptions struct {
	Pace     types.ReplayPace
	FromStep int
	ToStep   int
	Observe  ReplayStepObserver
}

// Orchestrator replays a sealed .cbox bundle step-by-step at $0 API cost,
// verifying Merkle integrity and invoking observers for CLI/WebSocket streaming.
type Orchestrator struct{}

// NewOrchestrator creates a deterministic replay orchestrator.
func NewOrchestrator() *Orchestrator {
	return &Orchestrator{}
}

// Run executes deterministic replay across the requested step range in r.
func (o *Orchestrator) Run(ctx context.Context, r *bundle.Reader, opts ReplayOptions) (*types.ReplayResult, error) {
	start := time.Now()
	meta, err := r.Meta()
	if err != nil {
		return nil, err
	}
	verifyRep, err := bundle.VerifyChain(r)
	if err != nil {
		return nil, err
	}
	steps, err := r.Steps(opts.FromStep, opts.ToStep)
	if err != nil {
		return nil, err
	}

	pace := opts.Pace
	if pace == "" {
		pace = types.PaceInstant
	}
	pc := proxy.NewPaceController(pace)
	pc.SetMaxRealtimeWait(60 * time.Millisecond)

	var costSaved float64
	replayed := 0
	for i, s := range steps {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if pace == types.PaceRealtime && s.DurationMS > 0 {
			_ = pc.Wait(ctx, s.DurationMS/10)
		}
		costSaved += s.CostUSD
		replayed++
		if opts.Observe != nil {
			opts.Observe(s, i+1, len(steps))
		}
	}

	return &types.ReplayResult{
		BundleID:       meta.ID,
		Success:        verifyRep.Valid && replayed == len(steps),
		StepsReplayed:  replayed,
		TotalSteps:     meta.StepCount,
		Pace:           pace,
		CostSavedUSD:   round4(costSaved),
		ReplayCostUSD:  0,
		DurationMS:     time.Since(start).Milliseconds(),
		MerkleVerified: verifyRep.Valid,
		CompletedAt:    time.Now().UTC(),
	}, nil
}

func round4(v float64) float64 {
	return float64(int(v*10000+0.5)) / 10000
}
