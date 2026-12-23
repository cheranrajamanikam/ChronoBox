<div align="center">

# CHRONO**BOX**

### Deterministic AI Agent Flight Recorder & Time-Travel Sandbox Debugger

**100% Repro · $0 Offline Replay · OTel `gen_ai.*` 2026 · Merkle `.cbox` · Zero API Keys**

[![CI](https://github.com/cheranrajamanikam/ChronoBox/actions/workflows/ci.yml/badge.svg)](https://github.com/cheranrajamanikam/ChronoBox/actions/workflows/ci.yml)

</div>

---

ChronoBox records every OpenTelemetry `gen_ai.*` span, OpenAI/Anthropic/Gemini SSE stream, MCP JSON-RPC 2.0 exchange, sandboxed `exec.jsonl` command, cgroup v2 memory sample, and content-addressed filesystem diff into a single **tamper-evident `.cbox` SQLite archive** sealed by a chained SHA-256 Merkle log.

Launch it with **zero API keys and $0 GPU spend** — 10 realistic multi-step crash bundles are embedded right inside the Go binary and mirrored in the React 19 Studio's offline fallback engine.

## Architecture

```text
  OTLP gen_ai.* (:4318) ──┐
  LLM / MCP Proxy (SSE) ──┼──► ChronoBox Core (.cbox SQLite + SHA-256 CAS)
  Sandbox + cgroup v2   ──┘         ├── Merkle Chain: H_n = SHA256(H_{n-1} || span || fs || exec)
                                    ├── $0 Deterministic SSE/MCP Replay Engine
                                    ├── 4-Signal Divergence Detector (prompt/tool/exit/fs)
                                    ├── Time-Travel Forking & Postmortem Generator
                                    └── Embedded React 19 Studio (/ & /studio)
```

## Quickstart (< 2 Seconds, Zero API Keys)

```bash
# Option A: Full Go backend + OTLP :4318 receiver + embedded 10 .cbox bundles
go run ./cmd/chronobox serve

# Option B: Standalone frontend Studio with automatic offline fallback
cd web && npm install && npm run dev
```

Open `http://localhost:8080` (or `http://localhost:5173`) to explore the flagship landing page and jump straight into `/studio?bundle=oom-kill-pandas-etl&step=42`.

## CLI Reference

| Command | Description |
|---------|-------------|
| `chronobox serve [--addr :8080] [--otlp-addr :4318]` | Start Studio UI, REST API, `/ws/live`, and OTLP receiver |
| `chronobox record --id run-1 -- python agent.py` | Record a sandboxed execution into a Merkle-sealed `.cbox` |
| `chronobox replay <id-or-path> [--pace instant]` | Deterministically replay at `$0.00` cost |
| `chronobox diff <expected.cbox> <actual.cbox>` | Run 4-signal divergence detection pinpointing Step-K |
| `chronobox fork --step K --prompt "..." <id>` | Branch from Step-K with a prompt, file, or tool-mock patch |
| `chronobox verify <id-or-path>` | Audit chained SHA-256 Merkle integrity |
| `chronobox inspect <id-or-path>` | Print spans, exceptions, agent transfers, and deliberation ratio |
| `chronobox export --format jsonl\|csv\|postmortem <id>` | Export flight records or incident Markdown postmortem |

## Documentation

- [Architecture Specification](docs/ARCHITECTURE.md)
- [2026 OTel `gen_ai.*` Compatibility Matrix](docs/OTEL_MATRIX.md)
- [10 Embedded `.cbox` Crash Bundles](docs/BUNDLES.md)
- [Python, Go & TypeScript SDK Guide](sdks/README.md)

## Docker

```bash
docker compose up --build
```
Exposes Studio/API on `:8080` and the OTLP/HTTP JSON trace receiver on `:4318/v1/traces`.
