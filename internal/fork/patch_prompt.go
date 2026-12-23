package fork

import (
	"fmt"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// ApplyPromptPatch mutates a step's system prompt or appends a message directive,
// recomputing the canonical prompt SHA-256 hash so divergence is precisely tracked.
func ApplyPromptPatch(step types.Step, patch types.ForkPatch) (types.Step, error) {
	if patch.Type != "prompt" {
		return step, fmt.Errorf("expected patch type 'prompt', got %q", patch.Type)
	}
	if strings.TrimSpace(patch.SystemPrompt) == "" && strings.TrimSpace(patch.MessageAppend) == "" {
		return step, fmt.Errorf("prompt patch requires system_prompt or message_append")
	}

	out := step
	if strings.TrimSpace(patch.SystemPrompt) != "" {
		out.SystemPrompt = patch.SystemPrompt
	}
	if strings.TrimSpace(patch.MessageAppend) != "" {
		if out.InputSummary != "" {
			out.InputSummary = out.InputSummary + " | PATCH: " + patch.MessageAppend
		} else {
			out.InputSummary = "PATCH: " + patch.MessageAppend
		}
	}
	out.PromptHash = bundle.HashBytes([]byte(out.SystemPrompt + "\n---\n" + out.InputSummary))
	out.IsDivergence = true
	out.DivergenceNote = "prompt patched at fork point"
	return out, nil
}
