import { useEffect, useState } from "react";
import { CheckCircle2 } from "lucide-react";
import { useBundleSession, useForkComparison, useTimeScrubber } from "../hooks/useChronoStudio";
import { fetchPostmortem, uploadBundleFile } from "../lib/api";
import type { FileDiff } from "../types/chronobox";
import { StudioCommandBar } from "../components/studio/StudioCommandBar";
import { PostmortemModal, UploadBundleModal } from "../components/studio/UploadAndPostmortemModals";
import { StepScrubber } from "../components/studio/StepScrubber";
import { MemoryCurveChart } from "../components/studio/MemoryCurveChart";
import { SpanDagTree } from "../components/studio/SpanDagTree";
import { TranscriptPane } from "../components/studio/TranscriptPane";
import { ChangedFilesTree } from "../components/studio/ChangedFilesTree";
import { DiffViewer } from "../components/studio/DiffViewer";
import { TerminalPlayback } from "../components/studio/TerminalPlayback";
import { TelemetryGauges } from "../components/studio/TelemetryGauges";
import { ForkDrawer } from "../components/studio/ForkDrawer";
import { ForkComparator } from "../components/studio/ForkComparator";

interface StudioPageProps {
  initialBundleId?: string;
  initialStep?: number;
  onNavigate: (path: string) => void;
}

export function StudioPage({ initialBundleId, initialStep, onNavigate }: StudioPageProps) {
  const { bundles, selectedId, setSelectedId, detail, mode, loading, lastReplay, runReplay } =
    useBundleSession(initialBundleId);
  const steps = detail?.steps ?? [];
  const { currentStep, setCurrentStep, playing, setPlaying, stepForward, stepBackward } =
    useTimeScrubber(steps.length, initialStep);
  const { forkResult, running: forkRunning, executeFork, clearFork } = useForkComparison();

  const [selectedDiff, setSelectedDiff] = useState<FileDiff | undefined>(undefined);
  const [forkOpen, setForkOpen] = useState(false);
  const [uploadOpen, setUploadOpen] = useState(false);
  const [postmortemOpen, setPostmortemOpen] = useState(false);
  const [postmortemMD, setPostmortemMD] = useState("");
  const [toast, setToast] = useState<string | null>(null);

  useEffect(() => {
    setSelectedDiff(detail?.diffs[0]);
    clearFork();
  }, [detail?.meta.id, clearFork]);

  // J / K keyboard step scrubbing (skip when typing in form controls).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement | null)?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (e.key === "j" || e.key === "J" || e.key === "ArrowRight") {
        e.preventDefault();
        stepForward();
      } else if (e.key === "k" || e.key === "K" || e.key === "ArrowLeft") {
        e.preventDefault();
        stepBackward();
      } else if (e.key === " ") {
        e.preventDefault();
        setPlaying((p) => !p);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [stepForward, stepBackward, setPlaying]);

  const showToast = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 3200);
  };

  const handleRunReplay = async () => {
    const res = await runReplay();
    showToast(`$0 Replay verified: ${res.steps_replayed}/${res.total_steps} steps (saved $${res.cost_saved_usd.toFixed(2)})`);
  };

  const handleOpenPostmortem = async () => {
    if (!detail) return;
    const md = await fetchPostmortem(detail, forkResult);
    setPostmortemMD(md);
    setPostmortemOpen(true);
  };

  const handleUpload = async (file: File) => {
    const meta = await uploadBundleFile(file);
    if (meta) {
      setSelectedId(meta.id);
      showToast(`Uploaded ${meta.id}.cbox`);
    } else {
      showToast("Offline mode active — run `chronobox serve` to persist uploaded .cbox files.");
    }
  };

  const activeStep = steps.find((s) => s.index === currentStep);
  const activeExec = detail?.exec.find((ex) => ex.step_index === currentStep);

  return (
    <div className="min-h-screen bg-[#050507] text-white flex flex-col">
      <StudioCommandBar
        bundles={bundles}
        selectedId={selectedId}
        onSelectBundle={(id) => {
          setSelectedId(id);
          onNavigate(`/studio?bundle=${encodeURIComponent(id)}`);
        }}
        verify={detail?.verify}
        mode={mode}
        onNavigateHome={() => onNavigate("/")}
        onRunReplay={handleRunReplay}
        onOpenFork={() => setForkOpen(true)}
        onOpenUpload={() => setUploadOpen(true)}
        onOpenPostmortem={handleOpenPostmortem}
      />

      {toast && (
        <div
          role="status"
          aria-live="polite"
          className="fixed bottom-5 right-5 z-50 inline-flex items-center gap-2 rounded-xl border border-emerald-500/40 bg-[#0A1310] px-4 py-2.5 font-mono-tech text-xs text-emerald-300 shadow-2xl"
        >
          <CheckCircle2 className="h-4 w-4" />
          {toast}
        </div>
      )}

      {loading || !detail ? (
        <div className="flex flex-1 items-center justify-center font-mono-tech text-sm text-zinc-500">
          Loading Merkle-sealed .cbox timeline…
        </div>
      ) : (
        <main className="flex-1 pb-10">
          <StepScrubber
            steps={steps}
            currentStep={currentStep}
            crashStep={detail.meta.crash_step}
            playing={playing}
            onTogglePlay={() => setPlaying((p) => !p)}
            onSelectStep={setCurrentStep}
            onPrev={stepBackward}
            onNext={stepForward}
            chartSlot={
              <MemoryCurveChart
                samples={detail.telemetry}
                currentStep={currentStep}
                limitMB={detail.meta.memory_limit_mb}
                onSelectStep={setCurrentStep}
              />
            }
          />

          {lastReplay && (
            <div className="mx-4 mt-3 rounded-xl border border-emerald-500/25 bg-emerald-500/[0.06] px-4 py-2 font-mono-tech text-xs text-emerald-300 lg:mx-6">
              Last replay: {lastReplay.steps_replayed}/{lastReplay.total_steps} steps · Merkle verified · $0.00 cost
              (saved ${lastReplay.cost_saved_usd.toFixed(2)}) in {lastReplay.duration_ms}ms
            </div>
          )}

          {forkResult && <ForkComparator result={forkResult} onClear={clearFork} />}

          {/* 3-Pane Forensic Workbench */}
          <div className="grid gap-4 p-4 lg:grid-cols-12 lg:p-6">
            {/* Pane 1: OTel gen_ai.* Span DAG + Transcript */}
            <div className="space-y-4 lg:col-span-4">
              <SpanDagTree spans={detail.spans} currentStep={currentStep} onSelectStep={setCurrentStep} />
              <TranscriptPane step={activeStep} />
            </div>

            {/* Pane 2: Changed Files + Split/Unified Diff Viewer */}
            <div className="space-y-4 lg:col-span-4">
              <ChangedFilesTree
                diffs={detail.diffs}
                selectedPath={selectedDiff?.path}
                onSelect={(d) => {
                  setSelectedDiff(d);
                  setCurrentStep(d.step_index);
                }}
              />
              <DiffViewer diff={selectedDiff ?? detail.diffs[0]} />
            </div>

            {/* Pane 3: exec.jsonl Terminal + Live Gauges */}
            <div className="space-y-4 lg:col-span-4">
              <TelemetryGauges step={activeStep} limitMB={detail.meta.memory_limit_mb} loop={detail.loop} />
              <TerminalPlayback record={activeExec} />
              <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-3.5">
                <div className="font-mono-tech text-[10px] uppercase tracking-[0.14em] text-[#FF7AA6] mb-1">
                  Recommended Remediation
                </div>
                <p className="text-xs leading-relaxed text-zinc-300">{detail.meta.recommended_fix}</p>
              </div>
            </div>
          </div>

          <ForkDrawer
            open={forkOpen}
            bundleId={detail.meta.id}
            defaultStep={currentStep || detail.meta.crash_step}
            recommendedFix={detail.meta.recommended_fix}
            defaultFilePath={detail.diffs[0]?.path}
            running={forkRunning}
            onClose={() => setForkOpen(false)}
            onSubmit={async (req) => {
              await executeFork(req);
              setForkOpen(false);
              showToast(`Fork executed from Step ${req.fork_step} ($0 replay)`);
            }}
          />

          <UploadBundleModal open={uploadOpen} onClose={() => setUploadOpen(false)} onUpload={handleUpload} />
          <PostmortemModal
            open={postmortemOpen}
            markdown={postmortemMD}
            bundleId={detail.meta.id}
            onClose={() => setPostmortemOpen(false)}
          />
        </main>
      )}
    </div>
  );
}
