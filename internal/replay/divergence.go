package replay

import (
	"fmt"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// CompareTrajectories runs all 4 divergence detectors (prompt_hash, tool_args, exit_code, fs_merkle)
// across expected and actual step timelines and pinpoints the exact first diverging step (Step-K).
func CompareTrajectories(bundleID string, expected, actual []types.Step) *types.DivergenceReport {
	report := &types.DivergenceReport{
		BundleID:    bundleID,
		FirstStep:   -1,
		GeneratedAt: time.Now().UTC(),
	}

	n := len(expected)
	if len(actual) < n {
		n = len(actual)
	}
	report.StepsCompared = n

	for i := 0; i < n; i++ {
		exp, act := expected[i], actual[i]
		var stepSignals []types.DivergenceSignal

		if sig := DetectPromptDrift(exp, act); sig != nil {
			stepSignals = append(stepSignals, *sig)
		}
		if sig := DetectToolDrift(exp, act); sig != nil {
			stepSignals = append(stepSignals, *sig)
		}
		stepSignals = append(stepSignals, DetectExecAndFSDrift(exp, act)...)

		if len(stepSignals) > 0 {
			report.Diverged = true
			if report.FirstStep == -1 {
				report.FirstStep = exp.Index
			}
			report.Signals = append(report.Signals, stepSignals...)
		} else {
			report.MatchedSteps++
		}
	}

	if len(expected) != len(actual) {
		report.Diverged = true
		extraIdx := n + 1
		if n > 0 && len(expected) > n {
			extraIdx = expected[n].Index
		} else if n > 0 && len(actual) > n {
			extraIdx = actual[n].Index
		}
		if report.FirstStep == -1 {
			report.FirstStep = extraIdx
		}
		report.Signals = append(report.Signals, types.DivergenceSignal{
			Kind:      "exit_code",
			StepIndex: extraIdx,
			Expected:  fmt.Sprintf("%d steps", len(expected)),
			Actual:    fmt.Sprintf("%d steps", len(actual)),
			Severity:  "warning",
			Detail:    fmt.Sprintf("trajectory length changed from %d to %d steps", len(expected), len(actual)),
		})
	}

	if report.Diverged {
		report.Summary = fmt.Sprintf("Diverged at Step %d (%d signals across %d compared steps; %d identical)",
			report.FirstStep, len(report.Signals), report.StepsCompared, report.MatchedSteps)
	} else {
		report.Summary = fmt.Sprintf("100%% deterministic match across all %d steps", report.StepsCompared)
	}
	return report
}
