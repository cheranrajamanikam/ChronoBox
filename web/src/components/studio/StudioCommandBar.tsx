import { ArrowLeft, FileText, GitFork, Play, ShieldCheck, Upload } from "lucide-react";
import type { BundleMeta, VerifyReport } from "../../types/chronobox";

interface StudioCommandBarProps {
  bundles: BundleMeta[];
  selectedId: string;
  onSelectBundle: (id: string) => void;
  verify?: VerifyReport;
  mode: "live" | "offline";
  onNavigateHome: () => void;
  onRunReplay: () => void;
  onOpenFork: () => void;
  onOpenUpload: () => void;
  onOpenPostmortem: () => void;
}

export function StudioCommandBar({
  bundles,
  selectedId,
  onSelectBundle,
  verify,
  mode,
  onNavigateHome,
  onRunReplay,
  onOpenFork,
  onOpenUpload,
  onOpenPostmortem,
}: StudioCommandBarProps) {
  return (
    <header className="sticky top-0 z-40 border-b border-white/[0.08] bg-[#07070B]/90 backdrop-blur-xl">
      <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 lg:px-6">
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={onNavigateHome}
            aria-label="Back to landing"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-white/10 bg-white/[0.03] text-zinc-400 hover:text-white transition-colors cursor-pointer"
          >
            <ArrowLeft className="h-4 w-4" />
          </button>

          <div className="font-display text-sm font-extrabold tracking-tight text-white">
            CHRONO<span className="text-[#FF0F5B]">BOX</span>
          </div>

          <select
            aria-label="Select crash bundle"
            value={selectedId}
            onChange={(e) => onSelectBundle(e.target.value)}
            className="rounded-lg border border-white/15 bg-[#0E0E14] px-3 py-1.5 font-mono-tech text-xs text-white focus:border-[#FF0F5B] focus:outline-none max-w-[260px]"
          >
            {bundles.map((b) => (
              <option key={b.id} value={b.id}>
                {b.id} ({b.step_count} steps)
              </option>
            ))}
          </select>

          <span
            className={`hidden sm:inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 font-mono-tech text-[10px] font-semibold ${
              verify?.valid !== false
                ? "border-emerald-500/35 bg-emerald-500/10 text-emerald-300"
                : "border-[#FF0F5B]/45 bg-[#FF0F5B]/15 text-[#FF8FB4]"
            }`}
          >
            <ShieldCheck className="h-3.5 w-3.5" />
            {verify?.valid !== false ? "SHA-256 VERIFIED" : "TAMPER ALERT"}
          </span>

          <span className="hidden md:inline-flex rounded-full border border-white/10 bg-white/[0.03] px-2 py-0.5 font-mono-tech text-[10px] text-zinc-400 uppercase">
            {mode === "live" ? "Live Go API" : "Offline Engine"}
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={onOpenUpload}
            className="inline-flex items-center gap-1.5 rounded-lg border border-white/12 bg-white/[0.03] px-3 py-1.5 text-xs font-medium text-zinc-300 hover:border-white/25 hover:text-white cursor-pointer"
          >
            <Upload className="h-3.5 w-3.5" />
            Upload .cbox
          </button>

          <button
            type="button"
            onClick={onRunReplay}
            className="inline-flex items-center gap-1.5 rounded-lg border border-emerald-500/35 bg-emerald-500/10 px-3 py-1.5 text-xs font-semibold text-emerald-300 hover:bg-emerald-500/20 cursor-pointer"
          >
            <Play className="h-3.5 w-3.5" />
            $0 Replay
          </button>

          <button
            type="button"
            onClick={onOpenFork}
            className="inline-flex items-center gap-1.5 rounded-lg bg-[#FF0F5B] px-3 py-1.5 text-xs font-semibold text-white shadow-[0_0_20px_rgba(255,15,91,0.45)] hover:bg-[#FF2E74] cursor-pointer"
          >
            <GitFork className="h-3.5 w-3.5" />
            Fork Step-K
          </button>

          <button
            type="button"
            onClick={onOpenPostmortem}
            className="inline-flex items-center gap-1.5 rounded-lg border border-white/12 bg-white/[0.03] px-3 py-1.5 text-xs font-medium text-zinc-300 hover:border-white/25 hover:text-white cursor-pointer"
          >
            <FileText className="h-3.5 w-3.5" />
            Postmortem
          </button>
        </div>
      </div>
    </header>
  );
}
