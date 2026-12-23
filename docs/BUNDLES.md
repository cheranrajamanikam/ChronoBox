# Embedded `.cbox` Crash Bundles

ChronoBox embeds **10 cryptographically verified `.cbox` crash bundles** directly in the Go binary (`bundles/embed.go`) and mirrors them in the browser offline engine (`web/src/offline/catalog.ts`) for instant $0 zero-key exploration.

| # | Bundle ID | Steps | Crash / Div Step | Failure Class | Recommended Fork Fix |
|---|-----------|-------|------------------|---------------|----------------------|
| 1 | `oom-kill-pandas-etl` | 42 | 42 / 34 | Cgroup 512MB OOM (`exit 137`) | Stream CSV with `chunksize=50_000` (RSS 512 → 214 MB) |
| 2 | `infinite-tool-retry-loop` | 38 | 38 / 12 | Pytest retry storm ($41.80) | Cap identical tool retries at 2; patch `tests/conftest.py` |
| 3 | `silent-file-corruption` | 28 | 28 / 19 | `config.yaml` truncation | Restore `tls.enabled` & `database.url` at Step 19 |
| 4 | `rate-limit-429-cascade` | 32 | 32 / 21 | HTTP 429 partial write | Add exponential backoff + idempotent WAL checkpoint |
| 5 | `prompt-injection-drift` | 24 | 24 / 14 | Unauthorized `.env` exfil | Isolate untrusted README chunks; enforce egress deny |
| 6 | `mcp-schema-mismatch` | 26 | 26 / 18 | JSON-RPC `-32602` | Map legacy `file_path` → `uri: file:///...` |
| 7 | `stale-context-poisoning` | 30 | 30 / 16 | Obsolete branch edit | Refresh HEAD to `main` before patching `middleware.go` |
| 8 | `subprocess-deadlock-timeout` | 22 | 22 / 20 | Interactive stdin SIGKILL | Append `--yes --non-interactive` flags to deploy CLI |
| 9 | `hallucinated-sql-migration` | 25 | 25 / 17 | `DROP TABLE` blocked | Replace with reversible `ALTER TABLE RENAME COLUMN` |
| 10 | `runaway-subagent-storm` | 36 | 36 / 9 | Recursive transfer budget cap | Set `max_transfer_depth: 2` and `allow_cycles: false` |

Verify or replay any embedded bundle directly from the CLI:

```bash
go run ./cmd/chronobox verify oom-kill-pandas-etl
go run ./cmd/chronobox replay oom-kill-pandas-etl
go run ./cmd/chronobox fork --step 34 --prompt "Use chunksize=50000" oom-kill-pandas-etl
```
