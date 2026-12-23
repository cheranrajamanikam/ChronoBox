import { useCallback, useEffect, useState } from "react";
import type { BundleDetail, BundleMeta, ForkRequest, ForkResult, ReplayResult } from "../types/chronobox";
import { listBundles, loadBundleDetail, subscribeLiveWS, triggerFork, triggerReplay } from "../lib/api";

export function useBundleSession(initialBundleId?: string) {
  const [bundles, setBundles] = useState<BundleMeta[]>([]);
  const [selectedId, setSelectedId] = useState<string>(initialBundleId || "oom-kill-pandas-etl");
  const [detail, setDetail] = useState<BundleDetail | null>(null);
  const [mode, setMode] = useState<"live" | "offline">("offline");
  const [loading, setLoading] = useState(true);
  const [lastReplay, setLastReplay] = useState<ReplayResult | null>(null);

  useEffect(() => {
    let active = true;
    listBundles().then((res) => {
      if (!active) return;
      setBundles(res.bundles);
      setMode(res.mode);
      if (initialBundleId && res.bundles.some((b) => b.id === initialBundleId)) {
        setSelectedId(initialBundleId);
      }
    });
    return () => {
      active = false;
    };
  }, [initialBundleId]);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setLastReplay(null);
    loadBundleDetail(selectedId).then((res) => {
      if (!active) return;
      setDetail(res.detail);
      setMode(res.mode);
      setLoading(false);
    });
    const unsub = subscribeLiveWS(() => {
      // live progress hooks ready for streaming updates
    });
    return () => {
      active = false;
      unsub();
    };
  }, [selectedId]);

  const runReplay = useCallback(async () => {
    const res = await triggerReplay(selectedId, "instant");
    setLastReplay(res);
    return res;
  }, [selectedId]);

  return { bundles, selectedId, setSelectedId, detail, mode, loading, lastReplay, runReplay };
}

export function useTimeScrubber(totalSteps: number, initialStep?: number) {
  const [currentStep, setCurrentStep] = useState<number>(initialStep && initialStep > 0 ? initialStep : 1);
  const [playing, setPlaying] = useState(false);

  useEffect(() => {
    if (initialStep && initialStep > 0 && initialStep <= Math.max(1, totalSteps)) {
      setCurrentStep(initialStep);
    } else if (totalSteps > 0 && currentStep > totalSteps) {
      setCurrentStep(totalSteps);
    }
  }, [totalSteps, initialStep]);

  useEffect(() => {
    if (!playing || totalSteps <= 0) return;
    const id = window.setInterval(() => {
      setCurrentStep((prev) => {
        if (prev >= totalSteps) {
          setPlaying(false);
          return prev;
        }
        return prev + 1;
      });
    }, 320);
    return () => window.clearInterval(id);
  }, [playing, totalSteps]);

  const stepForward = useCallback(() => {
    setPlaying(false);
    setCurrentStep((s) => Math.min(Math.max(1, totalSteps), s + 1));
  }, [totalSteps]);

  const stepBackward = useCallback(() => {
    setPlaying(false);
    setCurrentStep((s) => Math.max(1, s - 1));
  }, []);

  return { currentStep, setCurrentStep, playing, setPlaying, stepForward, stepBackward };
}

export function useForkComparison() {
  const [forkResult, setForkResult] = useState<ForkResult | null>(null);
  const [running, setRunning] = useState(false);

  const executeFork = useCallback(async (req: ForkRequest) => {
    setRunning(true);
    try {
      const res = await triggerFork(req);
      setForkResult(res);
      return res;
    } finally {
      setRunning(false);
    }
  }, []);

  const clearFork = useCallback(() => setForkResult(null), []);

  return { forkResult, running, executeFork, clearFork };
}
