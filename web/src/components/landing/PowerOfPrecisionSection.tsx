import React from "react";
import { motion } from "framer-motion";

interface PowerOfPrecisionSectionProps {
  widgetsSlot?: React.ReactNode;
}

export function PowerOfPrecisionSection({ widgetsSlot }: PowerOfPrecisionSectionProps) {
  return (
    <section className="bg-obsidian-grid border-b border-white/[0.06] py-24">
      <div className="mx-auto grid max-w-7xl gap-12 px-6 lg:grid-cols-12">
        <div className="lg:col-span-4 lg:sticky lg:top-28 lg:self-start">
          <span className="font-mono-tech text-xs uppercase tracking-[0.22em] text-[#FF7AA6]">
            Power of Precision
          </span>
          <h2 className="font-display mt-3 text-4xl font-extrabold text-white sm:text-5xl">
            Pinpoint the Exact Step. <span className="text-crimson-glow">Cut Waste to Zero.</span>
          </h2>
          <p className="mt-4 text-sm leading-relaxed text-zinc-400 sm:text-base">
            Traditional log debugging forces engineers to re-run expensive non-deterministic agent loops.
            ChronoBox turns every production crash into a deterministic lab specimen.
          </p>
        </div>

        <div className="grid gap-6 sm:grid-cols-2 lg:col-span-8">
          {/* Animated Crimson Vertical Comparison Bars */}
          <div className="glass-obsidian rounded-3xl p-7 sm:col-span-1">
            <div className="font-mono-tech text-[11px] uppercase tracking-[0.18em] text-zinc-500">
              Crash Reproducibility
            </div>
            <div className="mt-2 font-display text-2xl font-bold text-white">12% → 100%</div>

            <div className="mt-8 flex h-56 items-end justify-around gap-6 rounded-2xl border border-white/[0.06] bg-[#050507] p-6">
              <div className="flex flex-col items-center gap-2 h-full justify-end w-24">
                <span className="font-mono-tech text-xs text-zinc-400">12%</span>
                <motion.div
                  initial={{ height: "4%" }}
                  whileInView={{ height: "14%" }}
                  viewport={{ once: true, amount: 0.4 }}
                  transition={{ duration: 0.8, ease: [0.22, 1, 0.36, 1] }}
                  className="w-full rounded-t-xl bg-zinc-700"
                />
                <span className="text-[11px] text-zinc-500">Ad-hoc logs</span>
              </div>

              <div className="flex flex-col items-center gap-2 h-full justify-end w-24">
                <span className="font-mono-tech text-xs font-bold text-[#FF7AA6]">100%</span>
                <motion.div
                  initial={{ height: "8%" }}
                  whileInView={{ height: "88%" }}
                  viewport={{ once: true, amount: 0.4 }}
                  transition={{ duration: 1.0, ease: [0.22, 1, 0.36, 1] }}
                  className="w-full rounded-t-xl bg-gradient-to-t from-[#6B0628] via-[#FF0F5B] to-[#FF5E94] shadow-[0_0_28px_rgba(255,15,91,0.55)]"
                />
                <span className="text-[11px] text-white font-semibold">ChronoBox</span>
              </div>
            </div>
          </div>

          {widgetsSlot}
        </div>
      </div>
    </section>
  );
}
