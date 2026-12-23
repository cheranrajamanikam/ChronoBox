import { randomBytes } from "node:crypto";

export interface TraceContext {
  version: string;
  traceId: string;
  spanId: string;
  flags: string;
}

export function newTraceContext(sampled = true): TraceContext {
  return {
    version: "00",
    traceId: randomBytes(16).toString("hex"),
    spanId: randomBytes(8).toString("hex"),
    flags: sampled ? "01" : "00",
  };
}

export function formatTraceParent(ctx: TraceContext): string {
  return `${ctx.version}-${ctx.traceId}-${ctx.spanId}-${ctx.flags}`.toLowerCase();
}

export function parseTraceParent(raw: string): TraceContext {
  const parts = raw.trim().split("-");
  if (parts.length !== 4) {
    throw new Error(`Invalid traceparent: ${raw}`);
  }
  const [version, traceId, spanId, flags] = parts.map((p) => p.toLowerCase());
  if (version === "ff" || traceId.length !== 32 || spanId.length !== 16 || flags.length !== 2) {
    throw new Error(`Malformed traceparent fields: ${raw}`);
  }
  return { version, traceId, spanId, flags };
}

export function buildSandboxEnv(
  ctx: TraceContext,
  baggage: Record<string, string> = {},
  baseEnv: NodeJS.ProcessEnv = process.env
): NodeJS.ProcessEnv {
  const out: NodeJS.ProcessEnv = {};
  for (const [k, v] of Object.entries(baseEnv)) {
    if (k.toUpperCase() === "TRACEPARENT" || k.toUpperCase() === "BAGGAGE") continue;
    out[k] = v;
  }
  out.TRACEPARENT = formatTraceParent(ctx);
  const entries = Object.entries(baggage).sort(([a], [b]) => a.localeCompare(b));
  if (entries.length > 0) {
    out.BAGGAGE = entries.map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`).join(",");
  }
  return out;
}

export interface ChronoFetchOptions {
  proxyUrl?: string;
  traceContext?: TraceContext;
  toolCallId?: string;
}

export function createChronoFetch(
  baseFetch: typeof fetch = fetch,
  defaults: ChronoFetchOptions = {}
): typeof fetch {
  let step = 0;
  return async (input: RequestInfo | URL, init?: RequestInit) => {
    step += 1;
    const ctx = defaults.traceContext ?? newTraceContext();
    const headers = new Headers(init?.headers);
    headers.set("traceparent", formatTraceParent(ctx));
    headers.set("X-ChronoBox-Step", String(step));
    if (defaults.toolCallId) {
      headers.set("X-ChronoBox-Tool-Call-ID", defaults.toolCallId);
    }
    const target = defaults.proxyUrl && typeof input === "string" && input.startsWith("/")
      ? `${defaults.proxyUrl.replace(/\/$/, "")}${input}`
      : input;
    return baseFetch(target, { ...init, headers });
  };
}
