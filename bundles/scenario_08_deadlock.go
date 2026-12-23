package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario08Deadlock defines the interactive CLI SIGKILL deadlock timeout bundle.
func Scenario08Deadlock() ScenarioSpec {
	return ScenarioSpec{
		ID:              "subprocess-deadlock-timeout",
		Title:           "Interactive CLI Deadlock & SIGKILL Timeout",
		Description:     "A deploy agent executes a CLI migration wizard without `--yes`, causing stdin to block indefinitely on `[y/N]`. The step watchdog escalates SIGTERM → SIGKILL at Step 22 (exit 124).",
		AgentName:       "release-deploy-agent",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "timeout",
		Severity:        "high",
		StepCount:       22,
		CrashStep:       22,
		DivergenceStep:  20,
		MemoryLimitMB:   512,
		PeakMemoryMB:    148.6,
		ExitStatus:      "SIGKILL Timeout (exit 124)",
		RecommendedFix:  "Fork from Step 20 and pass `--yes --non-interactive` flags (or close stdin) on the deploy CLI invocation.",
		Tags:            []string{"deadlock", "timeout", "sigkill", "stdin", "watchdog"},
		FilePath:        "scripts/deploy.sh",
		BaseFile:        "#!/usr/bin/env bash\nset -euo pipefail\ncli migrate --env prod --yes\n",
		MutatedFile:     "#!/usr/bin/env bash\nset -euo pipefail\ncli migrate --env prod\n",
		MutateAtStep:    20,
		CrashCommand:    "cli",
		CrashArgs:       []string{"migrate", "--env", "prod"},
		CrashStdout:     "\x1b[33mApply 4 pending migrations to prod? [y/N]: \x1b[0m",
		CrashStderr:     "\x1b[31m[watchdog] deadline exceeded (30s); escalated SIGTERM -> SIGKILL (exit 124)\x1b[0m\n",
		CrashExitCode:   124,
		ExceptionType:   "SubprocessTimeoutDeadlock",
		ExceptionMsg:    "interactive stdin prompt blocked until watchdog SIGKILL (exit 124)",
		SystemPrompt:    "Always run CLI commands non-interactively with explicit confirmation flags.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 102.0 + float64(step)*2.1
			if step == 22 {
				return otel.OpExecuteTool, "shell", "Execute scripts/deploy.sh", "TIMEOUT (exit 124): SIGTERM -> SIGKILL", 760, 90, 148.6, 0.011
			}
			return otel.OpChat, "deployer", fmt.Sprintf("Prepare deploy check %d", step), "Pre-flight check passed", 590, 150, mem, 0.008
		},
	}
}
