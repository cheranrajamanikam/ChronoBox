import { AlertCircle, ArrowRight, CheckCircle2, DollarSign } from "lucide-react";

export function PrecisionWidgets() {
  return (
    <div className="flex flex-col gap-6 sm:col-span-1">
      {/* $42 -> $0 Cost Delta Widget */}
      <div className="glass-crimson rounded-3xl p-7">
        <div className="flex items-center justify-between">
          <span className="font-mono-tech text-[11px] uppercase tracking-[0.18em] text-[#FF9EC0]">
            Replay Spend / Debug Session
          </span>
          <DollarSign className="h-4 w-4 text-[#FF0F5B]" />
        </div>
        <div className="mt-5 flex items-center gap-4">
          <div>
            <div className="font-display text-3xl font-bold text-zinc-500 line-through">$42</div>
            <div className="text-[11px] text-zinc-500">Live retry burn</div>
          </div>
          <ArrowRight className="h-5 w-5 text-[#FF0F5B]" />
          <div>
            <div className="font-display text-5xl font-extrabold text-crimson-glow">$0</div>
            <div className="text-[11px] text-emerald-400 font-semibold">100% cached SSE/MCP</div>
          </div>
        </div>
      </div>

      {/* Step 18 OK / Step 19 DIVERGED Tiles */}
      <div className="grid grid-cols-2 gap-4">
        <div className="glass-obsidian rounded-2xl p-5 border-emerald-500/25">
          <div className="flex items-center justify-between mb-3">
            <span className="font-mono-tech text-xs text-zinc-400">Step 18</span>
            <CheckCircle2 className="h-4 w-4 text-emerald-400" />
          </div>
          <div className="font-display text-xl font-extrabold text-emerald-400">OK</div>
          <div className="mt-1 font-mono-tech text-[10px] text-zinc-500">fs_root: 9a4f2c…</div>
        </div>

        <div className="glass-crimson rounded-2xl p-5">
          <div className="flex items-center justify-between mb-3">
            <span className="font-mono-tech text-xs text-[#FF9EC0]">Step 19</span>
            <AlertCircle className="h-4 w-4 text-[#FF0F5B]" />
          </div>
          <div className="font-display text-xl font-extrabold text-white">DIVERGED</div>
          <div className="mt-1 font-mono-tech text-[10px] text-[#FF9EC0]">config.yaml truncated</div>
        </div>
      </div>
    </div>
  );
}
