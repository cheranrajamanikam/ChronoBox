import React from "react";
import { AlertTriangle, ChevronLeft, ChevronRight, Pause, Play, Zap } from "lucide-react";
import type { Step } from "../../types/chronobox";

interface StepScrubberProps {
  steps: Step[];
  currentStep: number;
  crashStep: number;
  playing: boolean;
  onTogglePlay: () => void;
  onSelectStep: (step: number) => void;
  onPrev: () => void;
  onNext: () => void;
  chartSlot?: React.ReactNode;
}

export function StepScrubber({
  steps,
  currentStep,
  crashStep,
  playing,
  onTogglePlay,
  onSelectStep,
  onPrev,
  onNext,
  chartSlot,
}: StepScrubberProps) {
  const total = Math.max(1, steps.length);
  const active = steps.find((s) => s.index === currentStep);

  return (
    <section className="border-b border-white/[0.08] bg-[#07070B] px-4 py-4 lg:px-6">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <button
            type="button"
            aria-label="Previous step"
            onClick={onPrev}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-white/10 bg-white/[0.03] text-zinc-300 hover:border-white/25 hover:text-white cursor-pointer"
          >
            <ChevronLeft className="h-4 w-4" />
          </button>
          <button
            type="button"
            aria-label={playing ? "Pause replay" : "Play timeline"}
            onClick={onTogglePlay}
            className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-[#FF0F5B] px-3 text-xs font-semibold text-white hover:bg-[#FF2E74] cursor-pointer"
          >
            {playing ? <Pause className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
            {playing ? "Pause" : "Scrub"}
          </button>
          <button
            type="button"
            aria-label="Next step"
            onClick={onNext}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-white/10 bg-white/[0.03] text-zinc-300 hover:border-white/25 hover:text-white cursor-pointer"
          >
            <ChevronRight className="h-4 w-4" />
          </button>

          <div className="ml-2 font-mono-tech text-xs text-white">
            Step <span className="text-[#FF0F5B] font-bold">{currentStep}</span>
            <span className="text-zinc-500"> / {total}</span>
          </div>
          {active && (
            <span className="hidden sm:inline-flex rounded-md border border-white/10 bg-white/[0.03] px-2 py-0.5 font-mono-tech text-[10px] text-zinc-400">
              {active.operation} · {active.memory_mb.toFixed(1)} MB · exit {active.exit_code}
            </span>
          )}
        </div>

        <div className="flex items-center gap-3 text-[11px] font-mono-tech text-zinc-500">
          <span className="inline-flex items-center gap-1 text-amber-300">
            <Zap className="h-3 w-3" /> Divergence
          </span>
          <span className="inline-flex items-center gap-1 text-[#FF7AA6]">
            <AlertTriangle className="h-3 w-3" /> Crash / OOM Pin (Step {crashStep})
          </span>
          <span className="hidden md:inline text-zinc-600">Keys: J / K</span>
        </div>
      </div>

      {/* Step glyphs & pins track */}
      <div className="relative flex items-center gap-1 overflow-x-auto pb-2">
        {steps.map((s) => {
          const isActive = s.index === currentStep;
          const isCrash = s.index === crashStep || s.oom_killed || s.exit_code !== 0;
          const isDiv = Boolean(s.is_divergence);
          return (
            <button
              key={s.index}
              type="button"
              title={`Step ${s.index}: ${s.operation} (${s.memory_mb} MB)`}
              onClick={() => onSelectStep(s.index)}
              className={`relative h-7 min-w-[14px] flex-1 rounded-sm transition-all cursor-pointer ${
                isActive
                  ? "bg-[#FF0F5B] shadow-[0_0_16px_rgba(255,15,91,0.8)] scale-y-110"
                  : isCrash
                    ? "bg-[#FF0F5B]/60 hover:bg-[#FF0F5B]"
                    : isDiv
                      ? "bg-amber-400/70 hover:bg-amber-400"
                      : s.operation === "execute_tool"
                        ? "bg-sky-500/35 hover:bg-sky-500/60"
                        : "bg-white/[0.1] hover:bg-white/[0.22]"
              }`}
            >
              {isCrash && (
                <span className="absolute -top-2 left-1/2 h-1.5 w-1.5 -translate-x-1/2 rounded-full bg-[#FF0F5B]" />
              )}
            </button>
          );
        })}
      </div>

      <input
        type="range"
        min={1}
        max={total}
        value={currentStep}
        aria-label="Timeline step scrubber"
        onChange={(e) => onSelectStep(Number(e.target.value))}
        className="w-full accent-[#FF0F5B] cursor-pointer"
      />

      {chartSlot && <div className="mt-3">{chartSlot}</div>}
    </section>
  );
}
