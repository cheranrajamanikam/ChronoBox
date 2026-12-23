import { useState } from "react";
import { motion } from "framer-motion";
import { ShieldCheck } from "lucide-react";

export function CapabilitiesBentoSection() {
  const [forkStep, setForkStep] = useState(34);

  return (
    <section className="bg-[#050507] border-b border-white/[0.06] py-24">
      <div className="mx-auto max-w-7xl px-6">
        <div className="mb-14 text-center">
          <span className="font-mono-tech text-xs uppercase tracking-[0.22em] text-[#FF7AA6]">
            Interactive Telemetry Primitives
          </span>
          <h2 className="font-display mt-3 text-4xl font-extrabold text-white sm:text-5xl">
            Engineered for Principal SREs
          </h2>
        </div>

        <div className="grid gap-6 md:grid-cols-2">
          {/* Radar ring */}
          <div className="glass-obsidian rounded-3xl p-8 flex flex-col justify-between">
            <div>
              <h3 className="font-display text-xl font-bold text-white">4-Signal Divergence Radar</h3>
              <p className="mt-1.5 text-sm text-zinc-400">
                Continuously monitors prompt hash, tool JSON args, exit codes, and FS Merkle roots.
              </p>
            </div>
            <div className="mt-8 flex items-center justify-center">
              <div className="relative h-40 w-40 rounded-full border border-[#FF0F5B]/30 flex items-center justify-center">
                <div className="h-24 w-24 rounded-full border border-[#FF0F5B]/25" />
                <motion.div
                  animate={{ rotate: 360 }}
                  transition={{ repeat: Infinity, duration: 5, ease: "linear" }}
                  className="absolute inset-0 rounded-full"
                  style={{
                    background: "conic-gradient(from 0deg, rgba(255,15,91,0.45), transparent 32%)",
                  }}
                />
                <span className="absolute h-2.5 w-2.5 rounded-full bg-[#FF0F5B] shadow-[0_0_14px_#FF0F5B]" />
              </div>
            </div>
          </div>

          {/* Cgroup waveform SVG */}
          <div className="glass-obsidian rounded-3xl p-8 flex flex-col justify-between">
            <div>
              <h3 className="font-display text-xl font-bold text-white">Linux cgroup v2 Memory Curve</h3>
              <p className="mt-1.5 text-sm text-zinc-400">
                Captures memory.current, peak RSS, and kernel OOM-kill markers synchronized per step.
              </p>
            </div>
            <svg viewBox="0 0 360 110" className="mt-8 w-full h-28">
              <line x1="0" y1="22" x2="360" y2="22" stroke="rgba(255,15,91,0.45)" strokeDasharray="5 5" />
              <text x="8" y="16" fill="#FF7AA6" fontSize="10" fontFamily="JetBrains Mono">
                memory.max = 512 MB
              </text>
              <path
                d="M 0 92 Q 80 86, 140 72 T 260 44 T 330 22 L 360 22 L 360 110 L 0 110 Z"
                fill="rgba(255,15,91,0.14)"
              />
              <path
                d="M 0 92 Q 80 86, 140 72 T 260 44 T 330 22 L 360 22"
                fill="none"
                stroke="#FF0F5B"
                strokeWidth="2.5"
              />
              <circle cx="330" cy="22" r="5" fill="#FF0F5B" />
            </svg>
          </div>

          {/* SHA-256 Pill */}
          <div className="glass-obsidian rounded-3xl p-8 flex flex-col justify-between">
            <div>
              <h3 className="font-display text-xl font-bold text-white">Cryptographic Tamper Proof</h3>
              <p className="mt-1.5 text-sm text-zinc-400">
                Every flight record is sealed by a chained SHA-256 Merkle hash across spans, disk, and exec.
              </p>
            </div>
            <div className="mt-8 inline-flex flex-wrap items-center gap-3 rounded-2xl border border-emerald-500/35 bg-emerald-500/10 px-5 py-4">
              <ShieldCheck className="h-5 w-5 text-emerald-400" />
              <span className="font-mono-tech text-xs font-semibold text-emerald-300">
                SHA-256 VERIFIED
              </span>
              <span className="font-mono-tech text-xs text-emerald-200/70">
                head: 4dafb86515c2…9f3a
              </span>
            </div>
          </div>

          {/* Live Fork Scrubber */}
          <div className="glass-crimson rounded-3xl p-8 flex flex-col justify-between">
            <div>
              <h3 className="font-display text-xl font-bold text-white">Interactive Fork Scrubber</h3>
              <p className="mt-1.5 text-sm text-zinc-300/80">
                Slide to any Step-K to inspect memory delta before launching a counterfactual branch.
              </p>
            </div>
            <div className="mt-8 space-y-3">
              <div className="flex items-center justify-between font-mono-tech text-xs">
                <span className="text-[#FF9EC0]">Fork Step K = {forkStep}</span>
                <span className="text-emerald-300">
                  Projected RSS: {Math.max(180, Math.round(112 + forkStep * 3.1))} MB
                </span>
              </div>
              <input
                type="range"
                min={1}
                max={42}
                value={forkStep}
                aria-label="Fork Step Scrubber"
                onChange={(e) => setForkStep(Number(e.target.value))}
                className="w-full accent-[#FF0F5B] cursor-pointer"
              />
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
