import { Activity, Cpu, DollarSign, GitFork, HardDrive, Network, Shield } from "lucide-react";
import { CircuitPulsePath } from "../motion/MotionPrimitives";
import { TiltGlassCard } from "../motion/TiltGlassCard";

const INPUTS = [
  { icon: Activity, label: "OTLP gen_ai.*", sub: ":4318/v1/traces JSON" },
  { icon: Network, label: "LLM / MCP Proxy", sub: "SSE & JSON-RPC 2.0" },
  { icon: Cpu, label: "Sandbox cgroups", sub: "exec.jsonl + RSS/OOM" },
];

const OUTPUTS = [
  { icon: DollarSign, label: "$0 Replay", sub: "Bit-for-bit cassette stream" },
  { icon: HardDrive, label: "FS Diff", sub: "Myers hunk + CAS SHA-256" },
  { icon: GitFork, label: "Time-Travel Fork", sub: "Patch & branch from Step-K" },
];

export function EngineFlowSection() {
  return (
    <section id="engine" className="relative overflow-hidden bg-obsidian-grid border-b border-white/[0.06] py-24">
      <div className="mx-auto max-w-7xl px-6">
        <div className="mb-14 text-center">
          <span className="font-mono-tech text-xs uppercase tracking-[0.22em] text-[#FF7AA6]">
            Core Architecture
          </span>
          <h2 className="font-display mt-3 text-4xl font-extrabold text-white sm:text-5xl">
            One Sealed <span className="text-crimson-glow">ChronoBox</span> Engine
          </h2>
          <p className="mx-auto mt-4 max-w-2xl text-sm text-zinc-400 sm:text-base">
            Every external boundary converges into a pure-Go SQLite timeline sealed by a chained
            SHA-256 Merkle log.
          </p>
        </div>

        <div className="relative grid gap-6 lg:grid-cols-11 lg:items-center">
          {/* Left Inputs */}
          <div className="space-y-4 lg:col-span-3">
            {INPUTS.map(({ icon: Icon, label, sub }) => (
              <div key={label} className="glass-obsidian flex items-center gap-3 rounded-2xl p-4">
                <div className="rounded-xl bg-white/[0.05] p-2.5 text-[#FF0F5B]">
                  <Icon className="h-5 w-5" />
                </div>
                <div>
                  <div className="font-display text-sm font-bold text-white">{label}</div>
                  <div className="font-mono-tech text-[11px] text-zinc-500">{sub}</div>
                </div>
              </div>
            ))}
          </div>

          {/* Left animated SVG circuit beams */}
          <div className="hidden lg:block lg:col-span-1">
            <svg viewBox="0 0 100 220" className="w-full h-56 overflow-visible">
              <CircuitPulsePath d="M 0 30 C 50 30, 50 110, 100 110" delay={0} />
              <CircuitPulsePath d="M 0 110 L 100 110" delay={0.5} />
              <CircuitPulsePath d="M 0 190 C 50 190, 50 110, 100 110" delay={1.0} />
            </svg>
          </div>

          {/* Raised 3D Glowing Crimson Core Cube */}
          <div className="lg:col-span-3">
            <TiltGlassCard crimson maxTilt={14} className="p-8 text-center">
              <div className="mx-auto mb-5 flex h-24 w-24 items-center justify-center rounded-3xl border border-[#FF0F5B]/60 bg-gradient-to-br from-[#FF0F5B] via-[#8F0A38] to-[#0A0509] shadow-[0_0_55px_rgba(255,15,91,0.65)]">
                <Shield className="h-10 w-10 text-white" />
              </div>
              <div className="font-display text-xl font-extrabold text-white">CHRONOBOX</div>
              <div className="mt-1 font-mono-tech text-[11px] text-[#FF9EC0]">
                H_n = SHA256(H_n-1 || span || fs || exec)
              </div>
              <div className="mt-4 inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1 font-mono-tech text-[10px] text-emerald-300">
                PURE-GO SQLITE · ZERO CGO
              </div>
            </TiltGlassCard>
          </div>

          {/* Right animated SVG circuit beams */}
          <div className="hidden lg:block lg:col-span-1">
            <svg viewBox="0 0 100 220" className="w-full h-56 overflow-visible">
              <CircuitPulsePath d="M 0 110 C 50 110, 50 30, 100 30" delay={0.2} />
              <CircuitPulsePath d="M 0 110 L 100 110" delay={0.7} />
              <CircuitPulsePath d="M 0 110 C 50 110, 50 190, 100 190" delay={1.2} />
            </svg>
          </div>

          {/* Right Outputs */}
          <div className="space-y-4 lg:col-span-3">
            {OUTPUTS.map(({ icon: Icon, label, sub }) => (
              <div key={label} className="glass-obsidian flex items-center gap-3 rounded-2xl p-4">
                <div className="rounded-xl bg-[#FF0F5B]/15 p-2.5 text-[#FF0F5B]">
                  <Icon className="h-5 w-5" />
                </div>
                <div>
                  <div className="font-display text-sm font-bold text-white">{label}</div>
                  <div className="font-mono-tech text-[11px] text-zinc-500">{sub}</div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
