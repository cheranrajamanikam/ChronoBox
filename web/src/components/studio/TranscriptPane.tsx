import { AlertTriangle, Bot, Terminal, User } from "lucide-react";
import type { Step } from "../../types/chronobox";

interface TranscriptPaneProps {
  step?: Step;
}

export function TranscriptPane({ step }: TranscriptPaneProps) {
  if (!step) {
    return (
      <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-4 text-xs text-zinc-500">
        Select a step to inspect its prompt, response, and tool transcript.
      </div>
    );
  }

  return (
    <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-3.5 space-y-3">
      <div className="flex items-center justify-between border-b border-white/[0.06] pb-2">
        <div className="font-mono-tech text-[11px] font-semibold text-white">
          Step {step.index} Transcript
        </div>
        <div className="font-mono-tech text-[10px] text-zinc-500">
          {step.input_tokens} in / {step.output_tokens} out · ${step.cost_usd.toFixed(4)}
        </div>
      </div>

      {step.system_prompt && (
        <div className="rounded-lg border border-white/[0.06] bg-white/[0.02] p-2.5">
          <div className="mb-1 flex items-center gap-1.5 font-mono-tech text-[10px] uppercase text-zinc-500">
            <User className="h-3 w-3" /> System Instruction
          </div>
          <p className="text-xs leading-relaxed text-zinc-300">{step.system_prompt}</p>
        </div>
      )}

      <div className="rounded-lg border border-sky-500/20 bg-sky-500/[0.05] p-2.5">
        <div className="mb-1 flex items-center gap-1.5 font-mono-tech text-[10px] uppercase text-sky-300">
          <Terminal className="h-3 w-3" /> Input / Action ({step.tool_name || step.operation})
        </div>
        <p className="text-xs leading-relaxed text-zinc-200">{step.input_summary}</p>
      </div>

      <div
        className={`rounded-lg border p-2.5 ${
          step.status === "ok"
            ? "border-emerald-500/20 bg-emerald-500/[0.05]"
            : "border-[#FF0F5B]/45 bg-[#FF0F5B]/10"
        }`}
      >
        <div
          className={`mb-1 flex items-center gap-1.5 font-mono-tech text-[10px] uppercase ${
            step.status === "ok" ? "text-emerald-300" : "text-[#FF8FB4]"
          }`}
        >
          {step.status === "ok" ? <Bot className="h-3 w-3" /> : <AlertTriangle className="h-3 w-3" />}
          Output ({step.status})
        </div>
        <p className="text-xs leading-relaxed text-zinc-100">{step.output_summary}</p>
        {step.error_message && (
          <p className="mt-1.5 font-mono-tech text-[11px] text-[#FF9EC0]">{step.error_message}</p>
        )}
      </div>

      <div className="flex flex-wrap gap-2 font-mono-tech text-[10px] text-zinc-500 pt-1">
        <span>prompt: {step.prompt_hash.slice(0, 12)}…</span>
        <span>merkle: {step.merkle_hash.slice(0, 12)}…</span>
      </div>
    </div>
  );
}
