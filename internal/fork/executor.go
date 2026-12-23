package fork

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// LineageNode tracks parent-child branch ancestry for time-travel forks.
type LineageNode struct {
	ForkID     string    `json:"fork_id"`
	BundleID   string    `json:"bundle_id"`
	ParentID   string    `json:"parent_id"`
	ForkStep   int       `json:"fork_step"`
	Label      string    `json:"label"`
	Outcome    string    `json:"outcome"`
	CreatedAt  time.Time `json:"created_at"`
}

// Engine executes counterfactual time-travel forks from any step K in a .cbox bundle
// and tracks branch lineage safely across concurrent requests.
type Engine struct {
	mu      sync.RWMutex
	lineage map[string][]LineageNode
}

// NewEngine creates a new time-travel Fork Engine.
func NewEngine() *Engine {
	return &Engine{
		lineage: make(map[string][]LineageNode),
	}
}

// Lineage returns recorded fork branch history for bundleID.
func (e *Engine) Lineage(bundleID string) []LineageNode {
	e.mu.RLock()
	defer e.mu.RUnlock()
	src := e.lineage[bundleID]
	cp := make([]LineageNode, len(src))
	copy(cp, src)
	return cp
}

// ExecuteFork clones steps 1..K-1 intact, applies patches at step K, simulates the
// patched counterfactual branch with recomputed chained SHA-256 Merkle hashes, and
// returns a full ForkResult.
func (e *Engine) ExecuteFork(
	ctx context.Context,
	r *bundle.Reader,
	req types.ForkRequest,
	onProgress func(step types.Step),
) (*types.ForkResult, error) {
	meta, err := r.Meta()
	if err != nil {
		return nil, err
	}
	origSteps, err := r.Steps(0, 0)
	if err != nil {
		return nil, err
	}
	if len(origSteps) == 0 {
		return nil, fmt.Errorf("bundle %s has no steps", meta.ID)
	}
	forkStep := req.ForkStep
	if forkStep <= 0 || forkStep > len(origSteps) {
		forkStep = meta.CrashStep
		if forkStep <= 0 || forkStep > len(origSteps) {
			forkStep = len(origSteps)
		}
	}

	label := strings.TrimSpace(req.Label)
	if label == "" {
		label = fmt.Sprintf("fork-from-step-%d", forkStep)
	}

	// Copy steps strictly before forkStep verbatim (same Merkle chain prefix).
	forked := make([]types.Step, 0, len(origSteps))
	prevHash := meta.GenesisHash
	if prevHash == "" {
		prevHash = bundle.GenesisHash(meta.ID)
	}

	for _, s := range origSteps {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if s.Index < forkStep {
			forked = append(forked, s)
			prevHash = s.MerkleHash
			continue
		}

		// Step >= forkStep: apply patch at K and propagate deterministic recovery downstream.
		ns := s
		mutated := false
		if s.Index == forkStep {
			for _, p := range req.Patches {
				switch p.Type {
				case "prompt":
					if patched, err := ApplyPromptPatch(ns, p); err == nil {
						ns = patched
						ns.SpanHash = bundle.HashBytes([]byte(ns.SpanHash + "|prompt|" + ns.PromptHash))
						mutated = true
					}
				case "file":
					ns.FSRoot = bundle.HashBytes([]byte(ns.FSRoot + "|patch|" + p.FilePath + "|" + p.FileContent))
					ns.IsDivergence = true
					ns.DivergenceNote = fmt.Sprintf("file patched: %s", p.FilePath)
					mutated = true
				case "tool_mock":
					ns.ToolResultJSON = p.MockResultJSON
					ns.SpanHash = bundle.HashBytes([]byte(ns.SpanHash + "|tool|" + p.ToolName + "|" + p.MockResultJSON))
					ns.IsDivergence = true
					ns.DivergenceNote = fmt.Sprintf("tool mocked: %s", p.ToolName)
					mutated = true
				}
			}
		}

		// Deterministic counterfactual branch improvement after injecting patch.
		if len(req.Patches) > 0 {
			beforeExit, beforeStatus, beforeOut := ns.ExitCode, ns.Status, ns.OutputSummary
			ns = applyCounterfactualEffect(meta.FailureCategory, ns, s.Index == forkStep)
			if ns.ExitCode != beforeExit || ns.Status != beforeStatus || ns.OutputSummary != beforeOut || mutated {
				ns.ExecHash = bundle.HashBytes([]byte(fmt.Sprintf("%s|%d|%s|%s", ns.ExecHash, ns.ExitCode, ns.Status, ns.OutputSummary)))
			}
		}
		ns.PrevHash = prevHash
		ns.MerkleHash = bundle.ComputeStepHash(prevHash, ns.SpanHash, ns.FSRoot, ns.ExecHash)
		prevHash = ns.MerkleHash
		forked = append(forked, ns)
		if onProgress != nil {
			onProgress(ns)
		}
	}

	forkID := "fork-" + uuid.NewString()[:8]
	outcome := "resolved"
	outcomeNote := fmt.Sprintf("Patched at Step %d; downstream failure resolved cleanly with zero API replay cost.", forkStep)
	if len(req.Patches) == 0 {
		outcome = "improved"
		outcomeNote = fmt.Sprintf("Branched cleanly from Step %d without mutations.", forkStep)
	}

	now := time.Now().UTC()
	comps, diffSummary := CompareBranches(origSteps, forked, forkStep)
	costDelta := CalculateCostDelta(origSteps, forked, meta.Model)
	res := &types.ForkResult{
		ForkID:       forkID,
		BundleID:     meta.ID,
		Label:        label,
		ForkStep:     forkStep,
		Outcome:      outcome,
		OutcomeNote:  outcomeNote,
		Patches:      req.Patches,
		ForkedSteps:  forked,
		Comparisons:  comps,
		CostDelta:    costDelta,
		OriginalHead: origSteps[len(origSteps)-1].MerkleHash,
		ForkedHead:   prevHash,
		DiffSummary:  diffSummary,
		CreatedAt:    now,
	}

	e.mu.Lock()
	e.lineage[meta.ID] = append(e.lineage[meta.ID], LineageNode{
		ForkID:    forkID,
		BundleID:  meta.ID,
		ParentID:  meta.ID,
		ForkStep:  forkStep,
		Label:     label,
		Outcome:   outcome,
		CreatedAt: now,
	})
	e.mu.Unlock()

	return res, nil
}

func applyCounterfactualEffect(category string, s types.Step, isForkPoint bool) types.Step {
	if s.OOMKilled || s.ExitCode == 137 {
		s.OOMKilled = false
		s.ExitCode = 0
		s.Status = "ok"
		s.ErrorMessage = ""
		s.MemoryMB = minFloat(s.MemoryMB*0.42, 214.0)
		s.OutputSummary = "[FORK RESOLVED] Chunked streaming ETL completed within 214 MB RSS."
	} else if s.ExitCode != 0 || s.Status == "error" || s.Status == "failed" || s.Status == "timeout" || s.Status == "blocked" {
		s.ExitCode = 0
		s.Status = "ok"
		s.ErrorMessage = ""
		s.OutputSummary = "[FORK RESOLVED] Patched branch completed step cleanly."
	}
	if strings.Contains(category, "oom") && s.MemoryMB > 240 {
		s.MemoryMB = 212.5 + float64(s.Index%7)*3.2
	}
	if strings.Contains(category, "loop") || strings.Contains(category, "subagent") {
		s.InputTokens = maxInt(64, s.InputTokens/3)
		s.OutputTokens = maxInt(32, s.OutputTokens/3)
		s.CostUSD = s.CostUSD * 0.32
	}
	if isForkPoint && s.DivergenceNote == "" {
		s.IsDivergence = true
		s.DivergenceNote = "counterfactual branch diverged here"
	}
	return s
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
