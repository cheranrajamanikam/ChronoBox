package replay

import (
	"fmt"
	"strconv"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// DetectExecAndFSDrift compares process exit code and filesystem Merkle root hash for a step.
func DetectExecAndFSDrift(expected, actual types.Step) []types.DivergenceSignal {
	var signals []types.DivergenceSignal
	if expected.ExitCode != actual.ExitCode {
		sev := "critical"
		if actual.ExitCode == 0 && expected.ExitCode != 0 {
			sev = "info" // Exit recovered compared to original failure.
		}
		signals = append(signals, types.DivergenceSignal{
			Kind:      "exit_code",
			StepIndex: expected.Index,
			Expected:  strconv.Itoa(expected.ExitCode),
			Actual:    strconv.Itoa(actual.ExitCode),
			Severity:  sev,
			Detail:    fmt.Sprintf("command exit code changed from %d to %d at step %d", expected.ExitCode, actual.ExitCode, expected.Index),
		})
	}
	if expected.FSRoot != "" && actual.FSRoot != "" && expected.FSRoot != actual.FSRoot {
		signals = append(signals, types.DivergenceSignal{
			Kind:      "fs_merkle",
			StepIndex: expected.Index,
			Expected:  expected.FSRoot,
			Actual:    actual.FSRoot,
			Severity:  "critical",
			Detail:    fmt.Sprintf("filesystem Merkle root diverged at step %d", expected.Index),
		})
	}
	return signals
}
