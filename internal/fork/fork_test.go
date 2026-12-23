package fork

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/proxy"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func TestCheckpointRestoreAndPatchInjectors(t *testing.T) {
	tmp := t.TempDir()
	bPath := filepath.Join(tmp, "fork.cbox")
	now := time.Now().UTC()
	w, err := bundle.Create(bPath, types.BundleMeta{
		ID:              "fork-oom-test",
		Title:           "OOM Test",
		Model:           "gpt-4.1",
		FailureCategory: "oom",
		CrashStep:       3,
		MemoryLimitMB:   512,
		CreatedAt:       now,
		RecommendedFix:  "Use chunked CSV reading (chunksize=50000).",
	})
	if err != nil {
		t.Fatal(err)
	}
	cas := bundle.NewBlobStore(w.DB())
	rawCfg := []byte("chunksize: 0\n")
	cfgHash, err := cas.Put(rawCfg)
	if err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	manifest := types.FSManifest{
		StepIndex: 2,
		Entries:   []types.FSEntry{{Path: "config.yaml", Size: int64(len(rawCfg)), Mode: 0o644, SHA256: cfgHash}},
	}
	manifest.RootHash = bundle.ComputeFSRoot(manifest.Entries)

	for i := 1; i <= 3; i++ {
		st := types.Step{
			Index:        i,
			Timestamp:    now.Add(time.Duration(i) * time.Second),
			Operation:    "execute_tool",
			Model:        "gpt-4.1",
			PromptHash:   bundle.HashBytes([]byte("p" + string(rune('0'+i)))),
			ToolName:     "run_etl",
			Status:       "ok",
			InputTokens:  500,
			OutputTokens: 200,
			MemoryMB:     float64(180 * i),
			CostUSD:      0.05,
			FSRoot:       manifest.RootHash,
		}
		var snap *types.FSManifest
		if i == 2 {
			snap = &manifest
		}
		if i == 3 {
			st.Status = "oom_killed"
			st.ExitCode = 137
			st.OOMKilled = true
			st.ErrorMessage = "cgroup memory.max exceeded (512MB)"
		}
		if _, err := w.AppendStep(st, nil, nil, nil, snap, nil); err != nil {
			_ = w.Close()
			t.Fatal(err)
		}
	}
	_ = w.Close()

	r, err := bundle.Open(bPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	restoreDir := filepath.Join(tmp, "restored")
	restoredManifest, err := MaterializeCheckpoint(r, 2, restoreDir)
	if err != nil {
		t.Fatalf("MaterializeCheckpoint: %v", err)
	}
	gotCfg, err := os.ReadFile(filepath.Join(restoreDir, "config.yaml"))
	if err != nil || string(gotCfg) != string(rawCfg) {
		t.Fatalf("restored config mismatch: %q err=%v", string(gotCfg), err)
	}

	// File patch injector.
	df, newRoot, err := ApplyFilePatch(restoreDir, restoredManifest, types.ForkPatch{
		Type:        "file",
		FilePath:    "config.yaml",
		FileContent: "chunksize: 50000\n",
	})
	if err != nil || newRoot == restoredManifest.RootHash || df.Additions == 0 {
		t.Fatalf("unexpected file patch result: diff=%+v root=%s err=%v", df, newRoot, err)
	}

	// Tool mock injector.
	matcher := proxy.NewMatcher(nil, proxy.MatchExact)
	if err := ApplyToolMock(matcher, 2, types.ForkPatch{
		Type:           "tool_mock",
		ToolName:       "run_etl",
		MockResultJSON: `{"status":"ok","rows":100000}`,
	}); err != nil {
		t.Fatalf("ApplyToolMock: %v", err)
	}
	mr, err := matcher.Match(2, "", "", "")
	if err != nil || !mr.Override {
		t.Fatalf("expected override match from tool mock, got %+v err=%v", mr, err)
	}

	// Full Fork execution + comparator + cost delta + postmortem.
	eng := NewEngine()
	forkRes, err := eng.ExecuteFork(context.Background(), r, types.ForkRequest{
		BundleID: "fork-oom-test",
		ForkStep: 2,
		Label:    "chunked-fix",
		Patches:  []types.ForkPatch{{Type: "prompt", MessageAppend: "Use chunksize=50000"}},
	}, nil)
	if err != nil {
		t.Fatalf("ExecuteFork: %v", err)
	}
	if forkRes.Outcome != "resolved" || forkRes.OriginalHead == forkRes.ForkedHead {
		t.Fatalf("expected resolved fork with new Merkle head: %+v", forkRes)
	}
	if forkRes.ForkedSteps[2].OOMKilled || forkRes.ForkedSteps[2].ExitCode != 0 {
		t.Fatalf("expected step 3 OOM resolved in forked branch: %+v", forkRes.ForkedSteps[2])
	}
	if forkRes.CostDelta.ReplayCost != 0 || forkRes.CostDelta.CostSavedUSD <= 0 {
		t.Fatalf("unexpected cost delta: %+v", forkRes.CostDelta)
	}

	meta, _ := r.Meta()
	steps, _ := r.Steps(0, 0)
	ver, _ := bundle.VerifyChain(r)
	md := GeneratePostmortem(meta, steps, ver, forkRes)
	if !strings.Contains(md, "SHA-256 VERIFIED") || !strings.Contains(md, "Verified Time-Travel Fork Fix") {
		t.Fatalf("postmortem missing expected sections:\n%s", md)
	}
}
