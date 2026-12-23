"""Deterministic LLM replay client and subprocess exec.jsonl recorder decorator."""

from __future__ import annotations

import functools
import hashlib
import json
import subprocess
import time
import urllib.request
from pathlib import Path
from typing import Any, Callable, Dict, List, Mapping, Optional, Sequence

from .context import TraceContext, build_sandbox_env, new_trace_context


def canonical_fingerprint(provider: str, endpoint: str, payload: Mapping[str, Any], tool_call_id: str = "") -> str:
    body = json.dumps(payload, sort_keys=True, separators=(",", ":")).encode("utf-8")
    h = hashlib.sha256()
    h.update(f"{provider.lower()}\n{endpoint.rstrip('/')}\n{tool_call_id}\n".encode("utf-8"))
    h.update(body)
    return h.hexdigest()


class ReplayLLMClient:
    """Zero-dependency HTTP client routing LLM calls through ChronoBox Record/Replay proxy."""

    def __init__(self, proxy_url: str = "http://127.0.0.1:8080", provider: str = "openai") -> None:
        self.proxy_url = proxy_url.rstrip("/")
        self.provider = provider
        self.step = 0

    def chat(
        self,
        messages: Sequence[Mapping[str, Any]],
        model: str = "gpt-4.1",
        tool_call_id: str = "",
        trace_ctx: Optional[TraceContext] = None,
    ) -> Dict[str, Any]:
        self.step += 1
        ctx = trace_ctx or new_trace_context()
        payload = {"model": model, "messages": list(messages)}
        headers = {
            "Content-Type": "application/json",
            "TRACEPARENT": ctx.format(),
            "X-ChronoBox-Step": str(self.step),
        }
        if tool_call_id:
            headers["X-ChronoBox-Tool-Call-ID"] = tool_call_id
        req = urllib.request.Request(
            f"{self.proxy_url}/v1/chat/completions",
            data=json.dumps(payload).encode("utf-8"),
            headers=headers,
            method="POST",
        )
        with urllib.request.urlopen(req, timeout=30) as resp:
            return json.loads(resp.read().decode("utf-8"))


def record_subprocess(exec_log_path: str | Path, step_index: int = 1, trace_ctx: Optional[TraceContext] = None) -> Callable[..., Any]:
    """Decorator wrapping a subprocess invocation helper to emit W3C-bound exec.jsonl rows."""

    def decorator(fn: Callable[..., subprocess.CompletedProcess[str]]) -> Callable[..., subprocess.CompletedProcess[str]]:
        @functools.wraps(fn)
        def wrapper(*args: Any, **kwargs: Any) -> subprocess.CompletedProcess[str]:
            ctx = trace_ctx or new_trace_context()
            env = build_sandbox_env(ctx, {"chronobox.step": str(step_index)}, kwargs.get("env"))
            kwargs["env"] = env
            t0 = time.monotonic()
            proc = fn(*args, **kwargs)
            dur_ms = int((time.monotonic() - t0) * 1000)

            cmd_list: List[str] = list(proc.args) if isinstance(proc.args, (list, tuple)) else [str(proc.args)]
            row = {
                "step_index": step_index,
                "command": cmd_list[0] if cmd_list else "",
                "args": cmd_list[1:],
                "stdout": proc.stdout or "",
                "stderr": proc.stderr or "",
                "exit_code": proc.returncode,
                "duration_ms": dur_ms,
                "trace_id": ctx.trace_id,
                "span_id": ctx.span_id,
                "traceparent": ctx.format(),
            }
            path = Path(exec_log_path)
            path.parent.mkdir(parents=True, exist_ok=True)
            with path.open("a", encoding="utf-8") as fh:
                fh.write(json.dumps(row) + "\n")
            return proc

        return wrapper

    return decorator
