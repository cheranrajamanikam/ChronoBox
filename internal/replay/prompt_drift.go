package replay

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// DetectPromptDrift checks whether prompt_hash or model version diverged at a step.
func DetectPromptDrift(expected, actual types.Step) *types.DivergenceSignal {
	if expected.Model != "" && actual.Model != "" && expected.Model != actual.Model {
		return &types.DivergenceSignal{
			Kind:      "prompt_hash",
			StepIndex: expected.Index,
			Expected:  expected.Model,
			Actual:    actual.Model,
			Severity:  "warning",
			Detail:    fmt.Sprintf("model version drifted from %q to %q", expected.Model, actual.Model),
		}
	}
	if expected.PromptHash != "" && actual.PromptHash != "" && expected.PromptHash != actual.PromptHash {
		return &types.DivergenceSignal{
			Kind:      "prompt_hash",
			StepIndex: expected.Index,
			Expected:  expected.PromptHash,
			Actual:    actual.PromptHash,
			Severity:  "critical",
			Detail:    fmt.Sprintf("canonical prompt SHA-256 hash drifted at step %d", expected.Index),
		}
	}
	return nil
}
