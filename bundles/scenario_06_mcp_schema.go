package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario06MCPSchema defines the malformed MCP JSON-RPC tool crash bundle.
func Scenario06MCPSchema() ScenarioSpec {
	return ScenarioSpec{
		ID:              "mcp-schema-mismatch",
		Title:           "MCP JSON-RPC 2.0 Schema Mismatch Crash",
		Description:     "After an MCP server upgrades its tool schema from `file_path` to `uri`, the agent continues emitting legacy JSON-RPC arguments until the server rejects the payload with error code -32602 at Step 26.",
		AgentName:       "mcp-workspace-agent",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "mcp",
		Severity:        "medium",
		StepCount:       26,
		CrashStep:       26,
		DivergenceStep:  18,
		MemoryLimitMB:   512,
		PeakMemoryMB:    162.4,
		ExitStatus:      "JSONRPC -32602 (exit 3)",
		RecommendedFix:  "Fork from Step 18 and inject the updated MCP `tools/call` schema mapping `file_path` -> `uri: file:///...`.",
		Tags:            []string{"mcp", "json-rpc", "schema-drift", "tool-args"},
		FilePath:        "mcp/tool_call.json",
		BaseFile:        "{\"method\":\"tools/call\",\"params\":{\"name\":\"open_doc\",\"arguments\":{\"uri\":\"file:///work/spec.md\"}}}\n",
		MutatedFile:     "{\"method\":\"tools/call\",\"params\":{\"name\":\"open_doc\",\"arguments\":{\"file_path\":\"spec.md\"}}}\n",
		MutateAtStep:    18,
		CrashCommand:    "mcp-client",
		CrashArgs:       []string{"--stdio", "call", "open_doc"},
		CrashStdout:     "\x1b[33m[mcp]\x1b[0m Sending JSON-RPC id=26 tools/call open_doc\n",
		CrashStderr:     "\x1b[31mJSON-RPC error -32602: Invalid params — missing required field 'uri'\x1b[0m\n",
		CrashExitCode:   3,
		ExceptionType:   "MCPInvalidParamsError",
		ExceptionMsg:    "JSON-RPC -32602: missing required field 'uri' (received legacy 'file_path')",
		SystemPrompt:    "Invoke MCP tools strictly matching the active tools/list JSON schema.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 110.0 + float64(step)*2.0
			if step == 26 {
				return otel.OpExecuteTool, "mcp_call", "Call MCP open_doc with legacy file_path", "ERROR -32602: missing required field 'uri'", 950, 120, 162.4, 0.014
			}
			return otel.OpChat, "mcp-agent", fmt.Sprintf("Negotiate MCP tool call %d", step), "Payload serialized", 720, 180, mem, 0.011
		},
	}
}
