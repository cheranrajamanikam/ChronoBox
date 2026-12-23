import type {
  BundleDetail,
  BundleMeta,
  ForkRequest,
  ForkResult,
  ReplayPace,
  ReplayResult,
} from "../types/chronobox";
import { OFFLINE_BUNDLES, getOfflineBundleDetail } from "../offline/catalog";
import {
  generateOfflinePostmortem,
  runOfflineFork,
  runOfflineReplay,
  verifyOfflineBundle,
} from "../offline/engine";

let cachedBackendMode: "live" | "offline" | null = null;

async function fetchJSON<T>(url: string, init?: RequestInit, timeoutMs = 1500): Promise<T> {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), timeoutMs);
  try {
    const res = await fetch(url, { ...init, signal: ctrl.signal });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return (await res.json()) as T;
  } finally {
    clearTimeout(timer);
  }
}

export async function detectBackendMode(): Promise<"live" | "offline"> {
  if (cachedBackendMode) return cachedBackendMode;
  try {
    const health = await fetchJSON<{ status: string }>("/api/v1/health", undefined, 900);
    cachedBackendMode = health.status === "ok" ? "live" : "offline";
  } catch {
    cachedBackendMode = "offline";
  }
  return cachedBackendMode;
}

export async function listBundles(): Promise<{ bundles: BundleMeta[]; mode: "live" | "offline" }> {
  const mode = await detectBackendMode();
  if (mode === "live") {
    try {
      const data = await fetchJSON<{ bundles: BundleMeta[] }>("/api/v1/bundles");
      if (data.bundles.length > 0) return { bundles: data.bundles, mode: "live" };
    } catch {
      cachedBackendMode = "offline";
    }
  }
  return { bundles: OFFLINE_BUNDLES, mode: "offline" };
}

export async function loadBundleDetail(id: string): Promise<{ detail: BundleDetail; mode: "live" | "offline" }> {
  const mode = await detectBackendMode();
  if (mode === "live") {
    try {
      const [metaRes, stepsRes, spansRes, execRes, diffRes, telRes, verifyRes] = await Promise.all([
        fetchJSON<{ meta: BundleMeta }>(`/api/v1/bundles/${id}`),
        fetchJSON<{ steps: BundleDetail["steps"] }>(`/api/v1/bundles/${id}/steps`),
        fetchJSON<{ spans: BundleDetail["spans"]; loop: BundleDetail["loop"] }>(`/api/v1/bundles/${id}/spans`),
        fetchJSON<{ exec: BundleDetail["exec"] }>(`/api/v1/bundles/${id}/exec`),
        fetchJSON<{ diffs: BundleDetail["diffs"] }>(`/api/v1/bundles/${id}/fs-diff`),
        fetchJSON<{ samples: BundleDetail["telemetry"] }>(`/api/v1/bundles/${id}/telemetry`),
        fetchJSON<{ report: BundleDetail["verify"] }>(`/api/v1/bundles/${id}/verify`),
      ]);
      return {
        mode: "live",
        detail: {
          meta: metaRes.meta,
          steps: stepsRes.steps ?? [],
          spans: spansRes.spans ?? [],
          loop: spansRes.loop,
          exec: execRes.exec ?? [],
          diffs: diffRes.diffs ?? [],
          telemetry: telRes.samples ?? [],
          verify: verifyRes.report,
        },
      };
    } catch {
      cachedBackendMode = "offline";
    }
  }
  const off = getOfflineBundleDetail(id) ?? getOfflineBundleDetail(OFFLINE_BUNDLES[0].id)!;
  return {
    mode: "offline",
    detail: { ...off, verify: verifyOfflineBundle(off) },
  };
}

export async function triggerReplay(bundleId: string, pace: ReplayPace = "instant"): Promise<ReplayResult> {
  if ((await detectBackendMode()) === "live") {
    try {
      return await fetchJSON<ReplayResult>(
        `/api/v1/bundles/${bundleId}/replay`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ pace }),
        },
        10000
      );
    } catch {
      // Fallback transparently to deterministic browser replay.
    }
  }
  return runOfflineReplay(bundleId, pace);
}

export async function triggerFork(req: ForkRequest): Promise<ForkResult> {
  if ((await detectBackendMode()) === "live") {
    try {
      return await fetchJSON<ForkResult>(
        `/api/v1/bundles/${req.bundle_id}/fork`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(req),
        },
        10000
      );
    } catch {
      // Fallback transparently to browser fork simulation.
    }
  }
  return runOfflineFork(req);
}

export async function fetchPostmortem(detail: BundleDetail, forkRes?: ForkResult | null): Promise<string> {
  if ((await detectBackendMode()) === "live") {
    try {
      const res = await fetchJSON<{ markdown: string }>(`/api/v1/bundles/${detail.meta.id}/postmortem?format=json`);
      return res.markdown;
    } catch {
      // Fallback to offline generator.
    }
  }
  return generateOfflinePostmortem(detail, forkRes);
}

export async function uploadBundleFile(file: File): Promise<BundleMeta | null> {
  if ((await detectBackendMode()) !== "live") return null;
  const form = new FormData();
  form.append("file", file);
  const res = await fetch("/api/v1/bundles/upload", { method: "POST", body: form });
  if (!res.ok) return null;
  return (await res.json()) as BundleMeta;
}

export function subscribeLiveWS(onEvent: (type: string, payload: unknown) => void): () => void {
  if (typeof window === "undefined" || cachedBackendMode !== "live") return () => {};
  const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
  let ws: WebSocket | null = null;
  try {
    ws = new WebSocket(`${proto}//${window.location.host}/ws/live`);
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(String(ev.data)) as { type: string; payload: unknown };
        onEvent(msg.type, msg.payload);
      } catch {
        // ignore malformed frame
      }
    };
  } catch {
    return () => {};
  }
  return () => ws?.close();
}
