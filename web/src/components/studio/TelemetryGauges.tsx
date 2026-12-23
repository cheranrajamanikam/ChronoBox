import { Activity, Cpu, MemoryStick } from "lucide-react";
import type { LoopReport, Step } from "../../types/chronobox";

interface TelemetryGaugesProps {
  step?: Step;
  limitMB: number;
  loop?: LoopReport;
}

export function TelemetryGauges({ step, limitMB, loop }: TelemetryGaugesProps) {
  const mem = step?.memory_mb ?? 0;
  const memPct = limitMB > 0 ? Math.min(100, Math.round((mem / limitMB) * 100)) : 0;
  const cpuPct = Math.min(100, Math.round(step?.cpu_percent ?? 0));
  const ratio = loop?.deliberation_ratio ?? 0;

  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
      <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-3">
        <div className="mb-2 flex items-center justify-between text-[11px] font-mono-tech">
          <span className="inline-flex items-center gap-1.5 text-zinc-400">
            <MemoryStick className="h-3.5 w-3.5 text-[#FF0F5B]" /> cgroup RAM
          </span>
          <span className={memPct >= 90 ? "text-[#FF6B9C] font-bold" : "text-white"}>
            {mem.toFixed(1)} / {limitMB} MB
          </span>
        </div>
        <div className="h-2 overflow-hidden rounded-full bg-white/[0.07]">
          <div
            className={`h-full rounded-full transition-all duration-300 ${
              memPct >= 90 ? "bg-[#FF0F5B] shadow-[0_0_12px_#FF0F5B]" : "bg-sky-400"
            }`}
            style={{ width: `${memPct}%` }}
          />
        </div>
      </div>

      <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-3">
        <div className="mb-2 flex items-center justify-between text-[11px] font-mono-tech">
          <span className="inline-flex items-center gap-1.5 text-zinc-400">
            <Cpu className="h-3.5 w-3.5 text-sky-400" /> CPU Util
          </span>
          <span className="text-white">{cpuPct}%</span>
        </div>
        <div className="h-2 overflow-hidden rounded-full bg-white/[0.07]">
          <div
            className="h-full rounded-full bg-emerald-400 transition-all duration-300"
            style={{ width: `${cpuPct}%` }}
          />
        </div>
      </div>

      <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-3">
        <div className="mb-1 flex items-center justify-between text-[11px] font-mono-tech">
          <span className="inline-flex items-center gap-1.5 text-zinc-400">
            <Activity className="h-3.5 w-3.5 text-amber-400" /> Deliberation
          </span>
          <span className="text-white font-bold">{ratio.toFixed(2)}x</span>
        </div>
        <div className="font-mono-tech text-[10px] text-zinc-500">
          {loop?.inference_calls ?? 0} chat / {loop?.tool_calls ?? 0} tool · {loop?.classification ?? "balanced"}
        </div>
      </div>
    </div>
  );
}
