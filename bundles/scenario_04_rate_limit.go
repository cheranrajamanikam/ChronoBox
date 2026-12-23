package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario04RateLimit defines the HTTP 429 cascade non-idempotent partial-write bundle.
func Scenario04RateLimit() ScenarioSpec {
	return ScenarioSpec{
		ID:              "rate-limit-429-cascade",
		Title:           "HTTP 429 Cascade & Partial Ledger Write",
		Description:     "An invoice-sync agent writes half of a batch to ledger.json before hitting an upstream HTTP 429 rate-limit storm. Without idempotency keys, retries duplicate records and corrupt reconciliation at Step 32.",
		AgentName:       "billing-sync-agent",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "rate-limit",
		Severity:        "high",
		StepCount:       32,
		CrashStep:       32,
		DivergenceStep:  21,
		MemoryLimitMB:   512,
		PeakMemoryMB:    264.8,
		ExitStatus:      "HTTP 429 Cascade (exit 42)",
		RecommendedFix:  "Fork from Step 21 with exponential backoff + jitter and an idempotent write-ahead checkpoint on `ledger.json`.",
		Tags:            []string{"429", "rate-limit", "idempotency", "partial-write", "openai"},
		FilePath:        "data/ledger.json",
		BaseFile:        "{\"batch_id\":\"b-104\",\"committed\":true,\"rows\":250}\n",
		MutatedFile:     "{\"batch_id\":\"b-104\",\"committed\":false,\"rows\":127,\"error\":\"429\"}\n",
		MutateAtStep:    21,
		CrashCommand:    "sync-ledger",
		CrashArgs:       []string{"--batch", "b-104", "--retry"},
		CrashStdout:     "\x1b[33m[sync]\x1b[0m Retry 5/5 failed: HTTP 429 Too Many Requests\n",
		CrashStderr:     "\x1b[31mDuplicateKeyError: 127 partial rows already committed in ledger.json\x1b[0m\n",
		CrashExitCode:   42,
		ExceptionType:   "RateLimitCascadeError",
		ExceptionMsg:    "HTTP 429 triggered non-idempotent partial write at row 127/250",
		SystemPrompt:    "Sync billing invoices with strict exactly-once idempotency.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 140.0 + float64(step)*3.9
			if step == 32 {
				return otel.OpExecuteTool, "http_post", "Commit remaining 123 invoice rows", "ERROR 429: non-idempotent partial write detected", 1800, 260, 264.8, 0.052
			}
			if step >= 21 {
				return otel.OpExecuteTool, "http_post", fmt.Sprintf("Retry batch b-104 attempt %d", step-20), "HTTP 429 Too Many Requests (Retry-After: 8s)", 1250, 190, mem, 0.031
			}
			return otel.OpChat, "sync", fmt.Sprintf("Prepare invoice chunk %d", step), "Chunk checksum validated", 780, 210, mem, 0.015
		},
	}
}
