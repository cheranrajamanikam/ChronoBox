# ChronoBox SDK Quick-Integration Guide

ChronoBox ships **zero-dependency** SDKs for Python, Go, and TypeScript/Node that bind every LLM call, MCP JSON-RPC exchange, and sandboxed subprocess directly to your OpenTelemetry `gen_ai.*` trace using W3C `TRACEPARENT` and `BAGGAGE`.

## 1. OpenAI (Python)

```python
from chronobox_sdk import ReplayLLMClient, new_trace_context

client = ReplayLLMClient(proxy_url="http://127.0.0.1:8080")
ctx = new_trace_context()
resp = client.chat(
    model="gpt-4.1",
    messages=[{"role": "user", "content": "Run ETL partition check"}],
    trace_ctx=ctx,
)
```

Export OTLP traces to `http://127.0.0.1:4318/v1/traces` with `gen_ai.operation.name=chat`.

## 2. Anthropic (Go)

```go
ctx := chronoboxsdk.WithTraceParent(context.Background(), tp)
httpClient := &http.Client{Transport: &chronoboxsdk.ReplayHTTPTransport{}}
req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", body)
resp, _ := httpClient.Do(req)
```

## 3. LangGraph / Subprocess Tools (Python)

```python
import subprocess
from chronobox_sdk import record_subprocess, new_trace_context

@record_subprocess(".chronobox/exec.jsonl", step_index=12, trace_ctx=new_trace_context())
def run_tool(cmd, env=None):
    return subprocess.run(cmd, capture_output=True, text=True, env=env)
```

Every child process automatically receives `TRACEPARENT` and `BAGGAGE` so OS commands correlate to the parent `execute_tool` span inside ChronoBox Studio.

## 4. MCP & TypeScript / Node

```ts
import { createChronoFetch, newTraceContext } from "@chronobox/sdk";
import { runWithExecLog } from "@chronobox/sdk/dist/exec.js";

const ctx = newTraceContext();
const chronoFetch = createChronoFetch(fetch, {
  proxyUrl: "http://127.0.0.1:8080",
  traceContext: ctx,
});

await chronoFetch("/mcp", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ jsonrpc: "2.0", id: 1, method: "tools/list", params: {} }),
});

await runWithExecLog("pytest", ["-q"], {
  execLogPath: ".chronobox/exec.jsonl",
  stepIndex: 1,
  traceContext: ctx,
});
```
