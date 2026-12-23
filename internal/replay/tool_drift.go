package replay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// DetectToolDrift detects tool name, argument value, or JSON key-schema divergence between steps.
func DetectToolDrift(expected, actual types.Step) *types.DivergenceSignal {
	if expected.ToolName != actual.ToolName {
		return &types.DivergenceSignal{
			Kind:      "tool_args",
			StepIndex: expected.Index,
			Expected:  expected.ToolName,
			Actual:    actual.ToolName,
			Severity:  "critical",
			Detail:    fmt.Sprintf("tool name changed from %q to %q at step %d", expected.ToolName, actual.ToolName, expected.Index),
		}
	}
	if expected.ToolArgsJSON == "" && actual.ToolArgsJSON == "" {
		return nil
	}

	expNorm := canonicalArgs(expected.ToolArgsJSON)
	actNorm := canonicalArgs(actual.ToolArgsJSON)
	if expNorm != actNorm {
		expKeys := jsonTopKeys(expected.ToolArgsJSON)
		actKeys := jsonTopKeys(actual.ToolArgsJSON)
		detail := fmt.Sprintf("tool arguments drifted for %q at step %d", expected.ToolName, expected.Index)
		if expKeys != actKeys {
			detail = fmt.Sprintf("tool JSON schema keys changed from [%s] to [%s] at step %d", expKeys, actKeys, expected.Index)
		}
		return &types.DivergenceSignal{
			Kind:      "tool_args",
			StepIndex: expected.Index,
			Expected:  expNorm,
			Actual:    actNorm,
			Severity:  "critical",
			Detail:    detail,
		}
	}
	return nil
}

func canonicalArgs(raw string) string {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return raw
	}
	b, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return string(bytes.TrimSpace(b))
}

func jsonTopKeys(raw string) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b, _ := json.Marshal(keys)
	return string(b)
}
