package fork

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// CompareBranches produces a side-by-side StepComparison slice aligning Original vs Forked trajectories.
func CompareBranches(origSteps, forkSteps []types.Step, forkStep int) ([]types.StepComparison, string) {
	maxLen := len(origSteps)
	if len(forkSteps) > maxLen {
		maxLen = len(forkSteps)
	}
	comps := make([]types.StepComparison, 0, maxLen)
	identical, resolved, diverged := 0, 0, 0

	for i := 0; i < maxLen; i++ {
		var hasOrig, hasFork bool
		var o, f types.Step
		if i < len(origSteps) {
			hasOrig = true
			o = origSteps[i]
		}
		if i < len(forkSteps) {
			hasFork = true
			f = forkSteps[i]
		}
		idx := i + 1
		if hasOrig {
			idx = o.Index
		} else if hasFork {
			idx = f.Index
		}

		if hasOrig && !hasFork {
			diverged++
			comps = append(comps, types.StepComparison{
				StepIndex:       idx,
				Status:          "removed",
				OriginalSummary: o.OutputSummary,
				OriginalExit:    o.ExitCode,
				OriginalMemMB:   o.MemoryMB,
				OriginalTokens:  o.InputTokens + o.OutputTokens,
				OriginalHash:    o.MerkleHash,
				DeltaNote:       "step eliminated in forked branch",
			})
			continue
		}
		if !hasOrig && hasFork {
			diverged++
			comps = append(comps, types.StepComparison{
				StepIndex:     idx,
				Status:        "added",
				ForkedSummary: f.OutputSummary,
				ForkedExit:    f.ExitCode,
				ForkedMemMB:   f.MemoryMB,
				ForkedTokens:  f.InputTokens + f.OutputTokens,
				ForkedHash:    f.MerkleHash,
				DeltaNote:     "new step executed in forked branch",
			})
			continue
		}

		status := "identical"
		note := ""
		if idx == forkStep {
			status = "patched"
			note = f.DivergenceNote
			if note == "" {
				note = "fork patch injected"
			}
			diverged++
		} else if o.MerkleHash != f.MerkleHash {
			if (o.ExitCode != 0 || o.OOMKilled || o.Status != "ok") && f.ExitCode == 0 && f.Status == "ok" {
				status = "resolved"
				note = fmt.Sprintf("exit %d -> 0; failure resolved", o.ExitCode)
				resolved++
			} else {
				status = "diverged"
				note = "downstream Merkle hash changed"
				diverged++
			}
		} else {
			identical++
		}

		comps = append(comps, types.StepComparison{
			StepIndex:       idx,
			Status:          status,
			OriginalSummary: o.OutputSummary,
			ForkedSummary:   f.OutputSummary,
			OriginalExit:    o.ExitCode,
			ForkedExit:      f.ExitCode,
			OriginalMemMB:   o.MemoryMB,
			ForkedMemMB:     f.MemoryMB,
			OriginalTokens:  o.InputTokens + o.OutputTokens,
			ForkedTokens:    f.InputTokens + f.OutputTokens,
			OriginalHash:    o.MerkleHash,
			ForkedHash:      f.MerkleHash,
			DeltaNote:       note,
		})
	}

	summary := fmt.Sprintf("%d identical, %d diverged, %d resolved (forked at Step %d)",
		identical, diverged, resolved, forkStep)
	return comps, summary
}
