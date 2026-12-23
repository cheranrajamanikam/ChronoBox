package replay

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestFourSignalDivergenceDetection(t *testing.T) {
	base := []types.Step{
		{Index: 1, Model: "gpt-4.1", PromptHash: "aaa", ToolName: "read_file", ToolArgsJSON: `{"path":"a.yaml"}`, ExitCode: 0, FSRoot: "fs1"},
		{Index: 2, Model: "gpt-4.1", PromptHash: "bbb", ToolName: "write_file", ToolArgsJSON: `{"path":"config.yaml","mode":"w"}`, ExitCode: 0, FSRoot: "fs2"},
		{Index: 3, Model: "gpt-4.1", PromptHash: "ccc", ToolName: "shell", ToolArgsJSON: `{"cmd":"pytest"}`, ExitCode: 0, FSRoot: "fs3"},
	}

	// Identical run -> 0 divergence.
	clean := CompareTrajectories("b1", base, base)
	if clean.Diverged || clean.FirstStep != -1 || clean.MatchedSteps != 3 {
		t.Fatalf("expected identical match, got %+v", clean)
	}

	// Diverge at step 2 across all 4 signals.
	mut := make([]types.Step, len(base))
	copy(mut, base)
	mut[1].PromptHash = "bbb-drifted"
	mut[1].ToolArgsJSON = `{"path":"config.yaml","truncate":true}`
	mut[1].ExitCode = 1
	mut[1].FSRoot = "fs2-corrupt"

	rep := CompareTrajectories("b1", base, mut)
	if !rep.Diverged || rep.FirstStep != 2 {
		t.Fatalf("expected divergence at step 2, got %+v", rep)
	}
	kinds := map[string]bool{}
	for _, s := range rep.Signals {
		kinds[s.Kind] = true
	}
	for _, want := range []string{"prompt_hash", "tool_args", "exit_code", "fs_merkle"} {
		if !kinds[want] {
			t.Fatalf("missing signal %q in %+v", want, rep.Signals)
		}
	}
}

func TestReplayOrchestrator(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rep.cbox")
	now := time.Now().UTC()
	w, err := bundle.Create(path, types.BundleMeta{ID: "rep-demo", Title: "Replay Demo", CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if _, err := w.AppendStep(types.Step{
			Index:      i,
			Timestamp:  now.Add(time.Duration(i) * time.Second),
			Operation:  "chat",
			Status:     "ok",
			CostUSD:    0.10,
			PromptHash: bundle.HashBytes([]byte("p")),
		}, nil, nil, nil, nil, nil); err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
	}
	_ = w.Close()

	r, err := bundle.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	seen := 0
	res, err := NewOrchestrator().Run(context.Background(), r, ReplayOptions{
		Pace: types.PaceInstant,
		Observe: func(_ types.Step, _, _ int) {
			seen++
		},
	})
	if err != nil {
		t.Fatalf("Orchestrator.Run: %v", err)
	}
	if !res.Success || !res.MerkleVerified || seen != 3 || res.ReplayCostUSD != 0 || res.CostSavedUSD < 0.29 {
		t.Fatalf("unexpected replay result: %+v seen=%d", res, seen)
	}
}
