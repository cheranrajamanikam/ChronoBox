"""W3C TRACEPARENT and BAGGAGE propagation helpers (zero external dependencies)."""

from __future__ import annotations

import os
import secrets
from dataclasses import dataclass
from typing import Dict, Mapping, Optional
from urllib.parse import quote, unquote


@dataclass(frozen=True)
class TraceContext:
    version: str
    trace_id: str
    span_id: str
    flags: str = "01"

    def format(self) -> str:
        return f"{self.version.lower()}-{self.trace_id.lower()}-{self.span_id.lower()}-{self.flags.lower()}"

    def child(self) -> "TraceContext":
        return TraceContext(
            version=self.version,
            trace_id=self.trace_id,
            span_id=secrets.token_hex(8),
            flags=self.flags,
        )


def new_trace_context(sampled: bool = True) -> TraceContext:
    return TraceContext(
        version="00",
        trace_id=secrets.token_hex(16),
        span_id=secrets.token_hex(8),
        flags="01" if sampled else "00",
    )


def parse_traceparent(raw: str) -> TraceContext:
    parts = raw.strip().split("-")
    if len(parts) != 4:
        raise ValueError(f"invalid traceparent: {raw!r}")
    version, trace_id, span_id, flags = [p.lower() for p in parts]
    if len(version) != 2 or version == "ff":
        raise ValueError("invalid traceparent version")
    if len(trace_id) != 32 or trace_id == "0" * 32:
        raise ValueError("invalid trace_id")
    if len(span_id) != 16 or span_id == "0" * 16:
        raise ValueError("invalid span_id")
    if len(flags) != 2:
        raise ValueError("invalid trace flags")
    int(trace_id, 16)
    int(span_id, 16)
    int(flags, 16)
    return TraceContext(version=version, trace_id=trace_id, span_id=span_id, flags=flags)


def encode_baggage(items: Mapping[str, str]) -> str:
    return ",".join(f"{quote(k)}={quote(v)}" for k, v in sorted(items.items()) if k)


def parse_baggage(raw: str) -> Dict[str, str]:
    out: Dict[str, str] = {}
    for member in raw.split(","):
        member = member.strip()
        if not member:
            continue
        member = member.split(";", 1)[0]
        if "=" not in member:
            continue
        k, v = member.split("=", 1)
        out[unquote(k.strip())] = unquote(v.strip())
    return out


def build_sandbox_env(
    ctx: TraceContext,
    baggage: Optional[Mapping[str, str]] = None,
    base_env: Optional[Mapping[str, str]] = None,
) -> Dict[str, str]:
    env = dict(base_env if base_env is not None else os.environ)
    for k in list(env.keys()):
        if k.upper() in ("TRACEPARENT", "BAGGAGE"):
            del env[k]
    env["TRACEPARENT"] = ctx.format()
    if baggage:
        encoded = encode_baggage(baggage)
        if encoded:
            env["BAGGAGE"] = encoded
    return env
