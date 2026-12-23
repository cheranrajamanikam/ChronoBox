import { AlertTriangle, CheckCircle2, Clock, DollarSign, EyeOff, Layers, ShieldCheck, Zap } from "lucide-react";
import { TiltGlassCard } from "../motion/TiltGlassCard";

const FROM_ITEMS = [
  { icon: AlertTriangle, label: "12% Repro", sub: "Flaky non-deterministic retries" },
  { icon: Clock, label: "4.5h Debug", sub: "Guessing from stale log lines" },
  { icon: DollarSign, label: "$42 Waste", sub: "Re-running live LLM loops" },
  { icon: EyeOff, label: "State Blind", sub: "Missing disk & cgroup context" },
];

const TO_ITEMS = [
  { icon: CheckCircle2, label: "100% Repro", sub: "Bit-for-bit SSE & MCP replay" },
  { icon: Zap, label: "1.8s Debug", sub: "Scrub directly to Step-K" },
  { icon: ShieldCheck, label: "$0 Replay", sub: "Cached offline cassette proxy" },
  { icon: Layers, label: "Step-Exact", sub: "Merkle-sealed FS + OTel DAG" },
];

export function HeroComparisonCards() {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <TiltGlassCard className="p-6 border-white/10" maxTilt={9}>
        <div className="mb-5 flex items-center justify-between">
          <span className="font-mono-tech text-[11px] uppercase tracking-[0.18em] text-zinc-500">
            From this
          </span>
          <span className="h-2 w-2 rounded-full bg-zinc-600" />
        </div>
        <div className="space-y-4">
          {FROM_ITEMS.map(({ icon: Icon, label, sub }) => (
            <div key={label} className="flex items-start gap-3 rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
              <div className="mt-0.5 rounded-lg bg-zinc-800/80 p-1.5 text-zinc-400">
                <Icon className="h-4 w-4" />
              </div>
              <div>
                <div className="font-display text-sm font-bold text-zinc-300">{label}</div>
                <div className="text-xs text-zinc-500">{sub}</div>
              </div>
            </div>
          ))}
        </div>
      </TiltGlassCard>

      <TiltGlassCard crimson className="p-6 sm:-translate-y-4" maxTilt={10}>
        <div className="mb-5 flex items-center justify-between">
          <span className="font-mono-tech text-[11px] uppercase tracking-[0.18em] text-[#FF7AA6]">
            To this
          </span>
          <span className="inline-flex items-center gap-1 rounded-full bg-[#FF0F5B]/20 px-2.5 py-0.5 text-[10px] font-semibold text-[#FF7AA6] border border-[#FF0F5B]/40">
            CHRONOBOX
          </span>
        </div>
        <div className="space-y-4">
          {TO_ITEMS.map(({ icon: Icon, label, sub }) => (
            <div key={label} className="flex items-start gap-3 rounded-xl border border-[#FF0F5B]/20 bg-[#FF0F5B]/[0.07] p-3">
              <div className="mt-0.5 rounded-lg bg-[#FF0F5B]/20 p-1.5 text-[#FF0F5B]">
                <Icon className="h-4 w-4" />
              </div>
              <div>
                <div className="font-display text-sm font-bold text-white">{label}</div>
                <div className="text-xs text-zinc-300/80">{sub}</div>
              </div>
            </div>
          ))}
        </div>
      </TiltGlassCard>
    </div>
  );
}
