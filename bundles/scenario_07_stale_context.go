package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario07StaleContext defines the obsolete git branch edit bundle.
func Scenario07StaleContext() ScenarioSpec {
	return ScenarioSpec{
		ID:              "stale-context-poisoning",
		Title:           "Stale Context Poisoning on Obsolete Branch",
		Description:     "An agent caches an old auth middleware signature from `legacy/v1` in its scratchpad and patches the deprecated branch, triggering merge conflicts and failing security tests at Step 30.",
		AgentName:       "pr-refactor-agent",
		Model:           "gemini-2.5-pro",
		Provider:        "gemini",
		FailureCategory: "context",
		Severity:        "medium",
		StepCount:       30,
		CrashStep:       30,
		DivergenceStep:  16,
		MemoryLimitMB:   512,
		PeakMemoryMB:    221.0,
		ExitStatus:      "MergeConflict (exit 1)",
		RecommendedFix:  "Fork from Step 16, refresh workspace HEAD to `main`, and re-apply the JWT rotation check cleanly.",
		Tags:            []string{"stale-context", "git", "branch-drift", "hallucination"},
		FilePath:        "internal/auth/middleware.go",
		BaseFile:        "package auth\n// branch: main\nfunc VerifyToken(tok string) bool { return len(tok) > 16 }\n",
		MutatedFile:     "package auth\n// branch: legacy/v1 (STALE)\nfunc VerifyOldToken(tok string) bool { return true }\n",
		MutateAtStep:    16,
		CrashCommand:    "git",
		CrashArgs:       []string{"merge", "--no-commit", "origin/main"},
		CrashStdout:     "\x1b[33mAuto-merging internal/auth/middleware.go\x1b[0m\n",
		CrashStderr:     "\x1b[31mCONFLICT (content): Merge conflict in internal/auth/middleware.go (exit 1)\x1b[0m\n",
		CrashExitCode:   1,
		ExceptionType:   "StaleBranchMergeConflict",
		ExceptionMsg:    "edited obsolete branch legacy/v1; conflicts with main auth signature",
		SystemPrompt:    "Always verify current git branch HEAD before editing source files.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 130.0 + float64(step)*3.0
			if step == 30 {
				return otel.OpExecuteTool, "git", "Merge patch onto origin/main", "CONFLICT (exit 1): internal/auth/middleware.go", 1340, 220, 221.0, 0.019
			}
			return otel.OpChat, "refactor", fmt.Sprintf("Plan refactor step %d", step), "Applied context edit", 810, 260, mem, 0.012
		},
	}
}
