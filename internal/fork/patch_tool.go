package fork

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/cheranrajamanikam/ChronoBox/internal/proxy"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ApplyToolMock installs a deterministic mocked tool response override at stepK
// inside the replay proxy's cassette Matcher.
func ApplyToolMock(matcher *proxy.Matcher, stepK int, patch types.ForkPatch) error {
	if matcher == nil {
		return fmt.Errorf("replay matcher is nil")
	}
	if patch.Type != "tool_mock" {
		return fmt.Errorf("expected patch type 'tool_mock', got %q", patch.Type)
	}
	if patch.MockResultJSON == "" {
		return fmt.Errorf("tool_mock patch requires mock_result_json")
	}
	// Validate JSON so malformed mock payloads fail early.
	var check any
	if err := json.Unmarshal([]byte(patch.MockResultJSON), &check); err != nil {
		return fmt.Errorf("mock_result_json must be valid JSON: %w", err)
	}

	override := types.CassetteEntry{
		ID:           "mock-" + uuid.NewString(),
		StepIndex:    stepK,
		Protocol:     "mcp-http",
		Provider:     "chronobox-mock",
		Endpoint:     "/tools/" + patch.ToolName,
		Method:       "POST",
		ToolCallID:   patch.ToolCallID,
		ResponseCode: 200,
		ResponseHdrs: map[string]string{"Content-Type": "application/json", "X-ChronoBox-Mock": "true"},
		ResponseBody: patch.MockResultJSON,
		CostUSD:      0,
		CreatedAt:    time.Now().UTC(),
	}
	matcher.SetStepOverride(stepK, override)
	return nil
}
