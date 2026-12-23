# ChronoBox Architecture Specification

ChronoBox is a zero-API-key, deterministic AI agent flight recorder and time-travel sandbox debugger built with **Go 1.24–1.26 (zero CGO)** and **React 19 / TypeScript**.

## System Overview

```text
  OTLP gen_ai.* (:4318) ──┐
  LLM/MCP Proxy (SSE)   ──┼──► ChronoBox Core (.cbox SQLite + CAS SHA-256)
  Sandbox + cgroup v2   ──┘         │
                                    ├──► Merkle Integrity Chain (H_n)
                                    ├──► $0 Deterministic Replay Engine
                                    ├──► 4-Signal Divergence Detector (Step-K)
                                    ├──► Time-Travel Fork & Postmortem Engine
                                    └──► Embedded React 19 Studio (/ & /studio)
```

## 1. OTel `gen_ai.*` 2026 Receiver (`internal/otel`)

- Listens on `:4318/v1/traces` for OTLP/HTTP JSON (including gzip) payloads.
- Normalizes `invoke_agent`, `chat`, and `execute_tool` spans into parent-child DAGs with agent-as-a-tool (`gen_ai.transfer.target.name`), command-execution attributes, and `gen_ai.execute_tool.exception` events.
- Propagates W3C `TRACEPARENT` and `BAGGAGE` environment variables into every sandbox process (case-insensitive deduplication for Windows compatibility).

## 2. Cryptographic `.cbox` Storage (`internal/bundle`)

Each `.cbox` archive is a single portable pure-Go SQLite database (`modernc.org/sqlite`, `journal_mode=DELETE`) storing:
- `bundle_meta`, `steps`, `spans`, `span_events`, `exec_records`, `fs_diffs`, `fs_snapshots`, `blobs` (SHA-256 CAS), `cassette_entries`, `telemetry_samples`, and `forks`.

**Merkle Integrity Chain:**
```text
H_0 = SHA256("chronobox-genesis:" || bundle_id)
H_n = SHA256(H_{n-1} || "|" || span_hash || "|" || fs_root || "|" || exec_hash)
```
Out-of-band SQL mutation of any span payload, `exec.jsonl` record, or filesystem root breaks verification immediately and pinpoints the exact first tampered step.

## 3. Dual-Mode $0 Proxy (`internal/proxy`)

- Canonicalizes JSON payloads (dropping volatile headers/fields and sorting keys deterministically) and computes SHA-256 fingerprints.
- Supports OpenAI, Anthropic, and Gemini SSE streaming adapters plus MCP JSON-RPC 2.0 (STDIO & HTTP/SSE).
- Replay mode matches `(step_idx, canonical_hash, tool_call_id)` and streams recorded SSE frames bit-for-bit at **$0.00 API cost**.

## 4. 4-Signal Divergence Detector & Time-Travel Forking (`internal/replay`, `internal/fork`)

- Compares two trajectories across four signals: `prompt_hash`, `tool_args` (including JSON key-schema drift), `exit_code`, and `fs_merkle` root.
- Restores the exact CAS filesystem snapshot at Step-K, injects a prompt, file-edit, or mocked tool JSON patch, executes a parallel counterfactual branch with recomputed Merkle hashes, and emits side-by-side diffs plus an automated Markdown postmortem.
