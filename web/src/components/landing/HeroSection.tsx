import React from "react";
import { motion } from "framer-motion";
import { ArrowUpRight, ShieldCheck, Terminal } from "lucide-react";

interface HeroSectionProps {
  onNavigate: (path: string) => void;
  rightSlot?: React.ReactNode;
}

export function HeroSection({ onNavigate, rightSlot }: HeroSectionProps) {
  return (
    <section className="relative overflow-hidden bg-obsidian-grid border-b border-white/[0.06]">
      {/* Volumetric radial crimson light field */}
      <div aria-hidden="true" className="pointer-events-none absolute -top-40 left-1/2 h-[620px] w-[1100px] -translate-x-1/2 crimson-radial blur-3xl" />

      <div className="relative mx-auto grid max-w-7xl gap-12 px-6 py-20 lg:grid-cols-12 lg:items-center lg:py-28">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.65, ease: [0.22, 1, 0.36, 1] }}
          className="lg:col-span-6"
        >
          <div className="mb-6 inline-flex items-center gap-2 rounded-full border border-[#FF0F5B]/35 bg-[#FF0F5B]/10 px-3.5 py-1.5 text-[11px] font-medium uppercase tracking-[0.14em] text-[#FF7AA6]">
            <ShieldCheck className="h-3.5 w-3.5 text-[#FF0F5B]" />
            Zero-API-Key · OTel gen_ai.* 2026 · Merkle .cbox
          </div>

          <h1 className="font-display text-5xl font-extrabold leading-[1.02] tracking-tight text-white sm:text-6xl lg:text-[68px]">
            100% Deterministic
            <br />
            <span className="text-zinc-400 font-semibold">with </span>
            <span className="text-crimson-glow">TIME-TRAVEL</span>
            <br />
            <span className="text-crimson-glow">REPLAY</span>
          </h1>

          <p className="mt-6 max-w-xl text-base leading-relaxed text-zinc-400 sm:text-lg">
            Flight-record every OpenTelemetry <code className="font-mono-tech text-zinc-200">gen_ai.*</code> span,
            SSE LLM frame, MCP tool call, and sandboxed filesystem diff into a tamper-evident
            <code className="font-mono-tech text-[#FF7AA6]"> .cbox</code> archive. Replay crashes at{" "}
            <strong className="text-white">$0 cost</strong> and fork time from Step-K.
          </p>

          <div className="mt-9 flex flex-wrap items-center gap-4">
            <button
              type="button"
              onClick={() => onNavigate("/studio")}
              className="group inline-flex items-center gap-3 rounded-full border border-[#FF0F5B]/50 bg-[#FF0F5B] px-6 py-3 text-sm font-semibold text-white shadow-[0_0_32px_rgba(255,15,91,0.5)] hover:bg-[#FF2E74] transition-all cursor-pointer"
            >
              Open Time-Travel Studio
              <ArrowUpRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5" />
            </button>
            <button
              type="button"
              onClick={() => onNavigate("/studio?bundle=oom-kill-pandas-etl&step=42")}
              className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/[0.04] px-5 py-3 text-sm font-medium text-zinc-200 hover:border-white/30 hover:bg-white/[0.08] transition-all cursor-pointer"
            >
              <Terminal className="h-4 w-4 text-[#FF0F5B]" />
              Inspect OOM Crash Demo
            </button>
          </div>
        </motion.div>

        <div className="lg:col-span-6">{rightSlot}</div>
      </div>
    </section>
  );
}
