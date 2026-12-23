# 2026 OpenTelemetry `gen_ai.*` Compatibility Matrix

ChronoBox natively implements the 2026 OpenTelemetry GenAI semantic conventions in `internal/otel/semconv.go` and `internal/metrics/histograms.go`.

## Span Operations

| Operation | Status | Description |
|-----------|--------|-------------|
| `invoke_agent` | Supported | Root agent lifecycle span |
| `chat` | Supported | LLM inference span with token & finish-reason tracking |
| `execute_tool` | Supported | Tool / command-execution / MCP call span |
| `embeddings` | Supported | Constant & decoder passthrough |
| `create_agent` | Supported | Normalized under `invoke_agent` tree category |

## Attribute Compatibility

| Attribute | Captured | Indexed / Analyzed |
|-----------|----------|--------------------|
| `gen_ai.operation.name` | Yes | Span DAG + Loop Detector |
| `gen_ai.provider.name` | Yes | Metadata + Replay Proxy |
| `gen_ai.request.model` | Yes | Drift Detector + Cost Delta |
| `gen_ai.agent.name` | Yes | Transfer Graph |
| `gen_ai.tool.name` / `gen_ai.tool.type` | Yes | Tool Filtering & Loop Signatures |
| `gen_ai.tool.call.id` / `arguments` / `result` | Yes | Cassette Matcher & Schema Drift |
| `gen_ai.transfer.target.name` | Yes | Agent-as-a-Tool Handoff Edges |
| `gen_ai.tool.command.*` | Yes | Bound to `exec.jsonl` via `TRACEPARENT` |
| `gen_ai.usage.input_tokens` / `output_tokens` | Yes | Histograms + Cost Calculator |
| `gen_ai.response.finish_reasons` | Yes | Step Transcript |
| `gen_ai.system_instructions` / `input.messages` / `output.messages` | Optional | Stored & Fork-Patchable |

## Events & Metrics

| Name | Type | Notes |
|------|------|-------|
| `gen_ai.execute_tool.exception` | Event | Extracted with `exception.type`, `message`, `escaped` |
| `gen_ai.client.operation.duration` | Histogram (s) | Explicit buckets `0.01s..81.92s`, p50/p95/p99 |
| `gen_ai.client.token.usage` | Histogram (`{token}`) | Explicit buckets `1..262144` |
| `gen_ai.execute_tool.duration` | Histogram (s) | Per-tool execution latency |
| `chronobox.agent.deliberation_ratio` | Derived | `inference_calls / max(1, tool_calls)` |
