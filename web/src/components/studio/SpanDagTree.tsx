import { useState } from "react";
import { AlertCircle, ChevronDown, ChevronRight, Cpu, MessageSquare, Workflow } from "lucide-react";
import type { Span } from "../../types/chronobox";

interface SpanDagTreeProps {
  spans: Span[];
  currentStep: number;
  onSelectStep: (step: number) => void;
}

export function SpanDagTree({ spans, currentStep, onSelectStep }: SpanDagTreeProps) {
  const [expanded, setExpanded] = useState(true);
  const root = spans.find((s) => !s.parent_span_id) ?? spans[0];
  const children = root ? spans.filter((s) => s.span_id !== root.span_id) : spans;

  const iconFor = (op: string) => {
    if (op === "invoke_agent") return <Workflow className="h-3.5 w-3.5 text-[#FF0F5B]" />;
    if (op === "execute_tool") return <Cpu className="h-3.5 w-3.5 text-sky-400" />;
    return <MessageSquare className="h-3.5 w-3.5 text-emerald-400" />;
  };

  return (
    <div className="rounded-xl border border-white/[0.08] bg-[#09090D] overflow-hidden">
      <div className="flex items-center justify-between border-b border-white/[0.06] px-3 py-2">
        <button
          type="button"
          onClick={() => setExpanded((v) => !v)}
          className="inline-flex items-center gap-1.5 font-mono-tech text-[11px] font-semibold text-zinc-200 cursor-pointer"
        >
          {expanded ? <ChevronDown className="h-3.5 w-3.5" /> : <ChevronRight className="h-3.5 w-3.5" />}
          OTel gen_ai.* Span DAG ({spans.length})
        </button>
        <span className="font-mono-tech text-[10px] text-zinc-500">trace</span>
      </div>

      {expanded && (
        <div className="max-h-60 overflow-y-auto p-2 space-y-1">
          {root && (
            <button
              type="button"
              onClick={() => onSelectStep(root.step_index)}
              className={`flex w-full items-center justify-between rounded-lg px-2.5 py-1.5 text-left text-xs transition-colors cursor-pointer ${
                root.step_index === currentStep
                  ? "bg-[#FF0F5B]/15 border border-[#FF0F5B]/40 text-white"
                  : "hover:bg-white/[0.04] text-zinc-300"
              }`}
            >
              <span className="flex items-center gap-2 truncate">
                {iconFor(root.operation_name)}
                <span className="font-mono-tech truncate">{root.name}</span>
              </span>
              <span className="font-mono-tech text-[10px] text-zinc-500 shrink-0 ml-2">
                {Math.round(root.duration_ms)}ms
              </span>
            </button>
          )}
          <div className="ml-4 border-l border-white/[0.08] pl-2 space-y-1">
            {children.map((sp) => {
              const isActive = sp.step_index === currentStep;
              const isErr = sp.status_code === "ERROR";
              return (
                <button
                  key={sp.span_id}
                  type="button"
                  onClick={() => onSelectStep(sp.step_index)}
                  className={`flex w-full items-center justify-between rounded-lg px-2 py-1 text-left text-[11px] transition-colors cursor-pointer ${
                    isActive
                      ? "bg-[#FF0F5B]/20 border border-[#FF0F5B]/45 text-white"
                      : isErr
                        ? "bg-[#FF0F5B]/10 text-[#FF9EC0] hover:bg-[#FF0F5B]/20"
                        : "hover:bg-white/[0.04] text-zinc-400"
                  }`}
                >
                  <span className="flex items-center gap-1.5 truncate">
                    {isErr ? <AlertCircle className="h-3 w-3 text-[#FF0F5B] shrink-0" /> : iconFor(sp.operation_name)}
                    <span className="font-mono-tech text-[10px] text-zinc-500">#{sp.step_index}</span>
                    <span className="font-mono-tech truncate">{sp.name}</span>
                  </span>
                  <span className="font-mono-tech text-[10px] text-zinc-500 shrink-0 ml-2">
                    {Math.round(sp.duration_ms)}ms
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
}
