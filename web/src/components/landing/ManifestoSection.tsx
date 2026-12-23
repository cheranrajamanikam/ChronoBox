import React from "react";
import { motion } from "framer-motion";
import { Play } from "lucide-react";

interface ManifestoSectionProps {
  onOpenPreview: () => void;
  modal?: React.ReactNode;
}

export function ManifestoSection({ onOpenPreview, modal }: ManifestoSectionProps) {
  return (
    <section className="relative overflow-hidden bg-[#050507] border-b border-white/[0.06] py-28 sm:py-36">
      {/* Volumetric crimson X light beams */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute left-1/2 top-1/2 h-[180px] w-[140%] -translate-x-1/2 -translate-y-1/2 rotate-[18deg] bg-gradient-to-r from-transparent via-[#FF0F5B]/35 to-transparent blur-2xl"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute left-1/2 top-1/2 h-[180px] w-[140%] -translate-x-1/2 -translate-y-1/2 -rotate-[18deg] bg-gradient-to-r from-transparent via-[#4C0519]/90 to-transparent blur-2xl"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute left-1/2 top-1/2 h-[2px] w-[120%] -translate-x-1/2 -translate-y-1/2 rotate-[18deg] bg-gradient-to-r from-transparent via-[#FF2E74]/80 to-transparent"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute left-1/2 top-1/2 h-[2px] w-[120%] -translate-x-1/2 -translate-y-1/2 -rotate-[18deg] bg-gradient-to-r from-transparent via-[#FF0F5B]/70 to-transparent"
      />

      <div className="relative mx-auto max-w-5xl px-6 text-center">
        <p className="font-mono-tech text-xs uppercase tracking-[0.26em] text-[#FF7AA6] mb-5">
          Flight-Recorded Determinism
        </p>
        <motion.h2
          initial={{ opacity: 0, scale: 0.96 }}
          whileInView={{ opacity: 1, scale: 1 }}
          viewport={{ once: true, amount: 0.4 }}
          transition={{ duration: 0.6 }}
          className="font-display text-4xl font-extrabold tracking-tight text-white sm:text-6xl lg:text-7xl"
        >
          …Every. Single. <span className="text-crimson-glow">Step.</span>
        </motion.h2>
        <p className="mx-auto mt-6 max-w-2xl text-base text-zinc-300/90 sm:text-lg">
          No flaky re-runs. No missing stderr. No mystery file truncation. Seal every step in a
          chained SHA-256 Merkle log and replay crashes identically on any laptop.
        </p>

        <div className="mt-10 flex justify-center">
          <button
            type="button"
            onClick={onOpenPreview}
            className="group glass-crimson inline-flex items-center gap-3 rounded-2xl px-6 py-4 text-left hover:scale-[1.02] transition-transform cursor-pointer"
          >
            <span className="inline-flex h-11 w-11 items-center justify-center rounded-xl bg-[#FF0F5B] text-white shadow-[0_0_24px_rgba(255,15,91,0.7)]">
              <Play className="h-5 w-5 fill-white ml-0.5" />
            </span>
            <div>
              <div className="font-display text-sm font-bold text-white">Preview Instant $0 Replay</div>
              <div className="font-mono-tech text-xs text-[#FF9EC0]">oom-kill-pandas-etl · Step 42/42 · 512MB</div>
            </div>
          </button>
        </div>
      </div>

      {modal}
    </section>
  );
}
