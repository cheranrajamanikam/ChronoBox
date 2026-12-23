package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario03FileCorruption defines the config.yaml truncation at step 19 bundle.
func Scenario03FileCorruption() ScenarioSpec {
	return ScenarioSpec{
		ID:              "silent-file-corruption",
		Title:           "Silent config.yaml Truncation at Step 19",
		Description:     "A DevOps refactoring agent overwrites config.yaml with a partial patch at Step 19, dropping TLS and database settings. The failure surfaces silently 9 steps later during service boot validation.",
		AgentName:       "devops-config-agent",
		Model:           "gemini-2.5-pro",
		Provider:        "gemini",
		FailureCategory: "corruption",
		Severity:        "critical",
		StepCount:       28,
		CrashStep:       28,
		DivergenceStep:  19,
		MemoryLimitMB:   512,
		PeakMemoryMB:    194.2,
		ExitStatus:      "YAMLParseError (exit 2)",
		RecommendedFix:  "Fork from Step 19 and restore the full `config.yaml` schema patch including `database.url` and `tls.enabled: true`.",
		Tags:            []string{"corruption", "yaml", "fs-diff", "silent-failure", "gemini"},
		FilePath:        "config.yaml",
		BaseFile:        "server:\n  host: 0.0.0.0\n  port: 8443\ntls:\n  enabled: true\ndatabase:\n  url: postgres://prod/app\n  pool_size: 20\n",
		MutatedFile:     "server:\n  host: 0.0.0.0\n  port:\n",
		MutateAtStep:    19,
		CrashCommand:    "app-server",
		CrashArgs:       []string{"--config", "config.yaml", "--validate"},
		CrashStdout:     "\x1b[33m[boot]\x1b[0m Loading config.yaml (37 bytes)...\n",
		CrashStderr:     "\x1b[31mYAMLParseError: missing required keys 'tls', 'database' (port is null)\x1b[0m\n",
		CrashExitCode:   2,
		ExceptionType:   "YAMLSchemaCorruptionError",
		ExceptionMsg:    "config.yaml truncated at step 19 from 112 bytes to 37 bytes",
		SystemPrompt:    "Safely update server settings while preserving all unrelated YAML keys.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 120.0 + float64(step)*2.6
			if step == 19 {
				return otel.OpExecuteTool, "write_file", "Update port field in config.yaml", "WARNING: wrote 37 bytes (truncated tls/database)", 820, 140, mem, 0.012
			}
			if step == 28 {
				return otel.OpExecuteTool, "validate_config", "Boot-validate config.yaml", "FAIL (exit 2): YAMLParseError missing tls & database", 910, 190, 194.2, 0.016
			}
			return otel.OpChat, "devops", fmt.Sprintf("Inspect config migration step %d", step), "State hash recorded", 640, 220, mem, 0.009
		},
	}
}
