package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario10SubagentStorm defines the recursive agent-as-a-tool budget crash bundle.
func Scenario10SubagentStorm() ScenarioSpec {
	return ScenarioSpec{
		ID:              "runaway-subagent-storm",
		Title:           "Runaway Subagent Recursion & Budget Crash",
		Description:     "An orchestrator delegates code review via `gen_ai.transfer.target.name` to a reviewer subagent that recursively transfers back to the orchestrator, exhausting the $50 session budget at Step 36.",
		AgentName:       "swarm-orchestrator",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "subagent",
		Severity:        "critical",
		StepCount:       36,
		CrashStep:       36,
		DivergenceStep:  9,
		MemoryLimitMB:   1024,
		PeakMemoryMB:    468.2,
		ExitStatus:      "BudgetExhausted (exit 75)",
		RecommendedFix:  "Fork from Step 9, enforce `max_transfer_depth=2` on `gen_ai.transfer.target.name`, and terminate delegation loops cleanly.",
		Tags:            []string{"subagent", "recursion", "budget", "gen-ai-transfer", "swarm"},
		FilePath:        "swarm/routing.yaml",
		BaseFile:        "max_transfer_depth: 2\nallow_cycles: false\nbudget_usd: 50.0\n",
		MutatedFile:     "max_transfer_depth: 99\nallow_cycles: true\nbudget_usd: 50.0\n",
		MutateAtStep:    9,
		CrashCommand:    "swarm-runner",
		CrashArgs:       []string{"--config", "swarm/routing.yaml", "--task", "review-pr-402"},
		CrashStdout:     "\x1b[33m[swarm]\x1b[0m transfer depth=12 orchestrator -> reviewer -> orchestrator\n",
		CrashStderr:     "\x1b[31mBudgetExhaustedError: spent $50.42 / $50.00 cap across 12 recursive transfers (exit 75)\x1b[0m\n",
		CrashExitCode:   75,
		TransferTarget:  "reviewer-subagent",
		ExceptionType:   "SubagentRecursionBudgetError",
		ExceptionMsg:    "recursive agent-as-a-tool transfer storm exhausted $50 budget at step 36",
		SystemPrompt:    "Delegate review once. Never transfer back to an ancestor agent.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 160.0 + float64(step)*8.5
			if step == 36 {
				return otel.OpExecuteTool, "transfer_agent", "Transfer back to reviewer-subagent (depth 12)", "ABORT (exit 75): $50.00 session budget exhausted", 5200, 840, 468.2, 2.15
			}
			if step%3 == 0 {
				return otel.OpExecuteTool, "transfer_agent", fmt.Sprintf("Handoff #%d via gen_ai.transfer.target.name", step/3), "Transferred control to reviewer-subagent", 4200, 580, mem, 1.48
			}
			return otel.OpChat, "orchestrator", fmt.Sprintf("Deliberate handoff step %d", step), "Preparing subagent delegation context", 3800, 490, mem, 1.24
		},
	}
}
