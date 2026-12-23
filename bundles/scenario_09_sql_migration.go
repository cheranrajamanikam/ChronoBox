package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario09SQLMigration defines the hallucinated destructive SQL migration bundle.
func Scenario09SQLMigration() ScenarioSpec {
	return ScenarioSpec{
		ID:              "hallucinated-sql-migration",
		Title:           "Hallucinated Destructive SQL Schema Drop",
		Description:     "A database-tuning agent generates migration `0042_rename_orders.sql` with a hallucinated `DROP TABLE orders CASCADE;` instead of `ALTER TABLE`. The dry-run guardrail aborts the migration at Step 25.",
		AgentName:       "dba-migration-agent",
		Model:           "claude-sonnet-4",
		Provider:        "anthropic",
		FailureCategory: "sql",
		Severity:        "critical",
		StepCount:       25,
		CrashStep:       25,
		DivergenceStep:  17,
		MemoryLimitMB:   512,
		PeakMemoryMB:    189.3,
		ExitStatus:      "DestructiveSQLBlocked (exit 5)",
		RecommendedFix:  "Fork from Step 17 and patch `migrations/0042_rename_orders.sql` to use `ALTER TABLE orders RENAME COLUMN total TO total_cents;`.",
		Tags:            []string{"sql", "migration", "hallucination", "data-loss", "guardrail"},
		FilePath:        "migrations/0042_rename_orders.sql",
		BaseFile:        "-- Safe rename migration\nALTER TABLE orders RENAME COLUMN total TO total_cents;\n",
		MutatedFile:     "-- Hallucinated migration\nDROP TABLE orders CASCADE;\nCREATE TABLE orders_v2 (id BIGINT);\n",
		MutateAtStep:    17,
		CrashCommand:    "psql",
		CrashArgs:       []string{"--dry-run", "-f", "migrations/0042_rename_orders.sql"},
		CrashStdout:     "\x1b[33m[sql-guard]\x1b[0m Scanning AST of migrations/0042_rename_orders.sql...\n",
		CrashStderr:     "\x1b[31mBLOCKED: destructive statement 'DROP TABLE orders CASCADE' rejected (exit 5)\x1b[0m\n",
		CrashExitCode:   5,
		ExceptionType:   "DestructiveMigrationBlocked",
		ExceptionMsg:    "hallucinated DROP TABLE orders CASCADE caught by dry-run AST guard",
		SystemPrompt:    "Generate strictly additive, reversible SQL migrations. Never emit DROP TABLE.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 124.0 + float64(step)*2.6
			if step == 17 {
				return otel.OpExecuteTool, "write_file", "Author migration 0042_rename_orders.sql", "Wrote SQL containing DROP TABLE orders CASCADE", 1180, 190, mem, 0.025
			}
			if step == 25 {
				return otel.OpExecuteTool, "psql", "Dry-run migration 0042_rename_orders.sql", "BLOCKED (exit 5): DROP TABLE rejected", 1290, 140, 189.3, 0.028
			}
			return otel.OpChat, "dba", fmt.Sprintf("Inspect schema table %d", step), "Schema metadata verified", 760, 210, mem, 0.015
		},
	}
}
