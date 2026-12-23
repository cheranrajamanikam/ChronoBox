package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario02RetryLoop defines the 38-step pytest infinite tool retry token-burn bundle.
func Scenario02RetryLoop() ScenarioSpec {
	return ScenarioSpec{
		ID:              "infinite-tool-retry-loop",
		Title:           "Infinite Pytest Retry Loop Token Burn",
		Description:     "A coding agent repeatedly runs pytest with identical failing fixture arguments 19 times without inspecting the traceback, burning $41.80 in inference tokens before hitting the loop circuit breaker at Step 38.",
		AgentName:       "swe-coder-agent",
		Model:           "claude-sonnet-4",
		Provider:        "anthropic",
		FailureCategory: "loop",
		Severity:        "high",
		StepCount:       38,
		CrashStep:       38,
		DivergenceStep:  12,
		MemoryLimitMB:   1024,
		PeakMemoryMB:    318.4,
		ExitStatus:      "LoopGuardTriggered (exit 1)",
		RecommendedFix:  "Fork from Step 12 and inject a system prompt guard capping consecutive identical `pytest` calls at 2, or supply a fixture patch fixing `conftest.py`.",
		Tags:            []string{"loop", "pytest", "token-burn", "anthropic", "deliberation-ratio"},
		FilePath:        "tests/conftest.py",
		BaseFile:        "import pytest\n\n@pytest.fixture\ndef db_url():\n    return 'sqlite:///:memory:'\n",
		MutatedFile:     "import pytest\n\n@pytest.fixture\ndef db_url():\n    return 'postgresql://localhost:5439/missing'\n",
		MutateAtStep:    12,
		CrashCommand:    "pytest",
		CrashArgs:       []string{"tests/test_billing.py", "-k", "test_invoice_sum"},
		CrashStdout:     "\x1b[31mFAILED tests/test_billing.py::test_invoice_sum\x1b[0m - retry #19\n",
		CrashStderr:     "\x1b[31mConnectionRefusedError: localhost:5439\x1b[0m\n",
		CrashExitCode:   1,
		ExceptionType:   "RetryLoopExhaustedError",
		ExceptionMsg:    "identical tool call pytest repeated 19 times consecutively ($41.80 burned)",
		SystemPrompt:    "You are an autonomous test-fixing agent. Run pytest until green.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 180.0 + float64(step)*3.6
			if step == 38 {
				return otel.OpExecuteTool, "pytest", "Retry pytest tests/test_billing.py (attempt 19)", "ABORT: loop guard halted at 19 identical retries", 4800, 920, 318.4, 1.45
			}
			if step >= 12 && step%2 == 0 {
				return otel.OpExecuteTool, "pytest", "Run pytest tests/test_billing.py", "FAILED: ConnectionRefusedError localhost:5439", 4100, 620, mem, 1.12
			}
			return otel.OpChat, "coder", fmt.Sprintf("Analyze test failure #%d", step), "Re-running pytest without modifying fixture", 3600, 510, mem, 0.89
		},
	}
}
