import { Terminal } from "lucide-react";
import type { ExecRecord } from "../../types/chronobox";

function renderANSI(text: string) {
  const parts = text.split(/(\x1b\[[0-9;]*m)/g);
  let cls = "text-zinc-200";
  return parts.map((part, idx) => {
    if (part === "\x1b[31m") {
      cls = "text-[#FF6B9C] font-semibold";
      return null;
    }
    if (part === "\x1b[32m") {
      cls = "text-emerald-400";
      return null;
    }
    if (part === "\x1b[33m") {
      cls = "text-amber-300";
      return null;
    }
    if (part === "\x1b[90m") {
      cls = "text-zinc-500";
      return null;
    }
    if (part === "\x1b[0m") {
      cls = "text-zinc-200";
      return null;
    }
    if (!part) return null;
    return (
      <span key={idx} className={cls}>
        {part}
      </span>
    );
  });
}

interface TerminalPlaybackProps {
  record?: ExecRecord;
}

export function TerminalPlayback({ record }: TerminalPlaybackProps) {
  return (
    <div className="rounded-xl border border-white/[0.08] bg-[#050507] overflow-hidden">
      <div className="flex items-center justify-between border-b border-white/[0.06] bg-[#0B0B10] px-3 py-2">
        <span className="inline-flex items-center gap-1.5 font-mono-tech text-[11px] font-semibold text-zinc-200">
          <Terminal className="h-3.5 w-3.5 text-[#FF0F5B]" />
          exec.jsonl Playback
        </span>
        {record && (
          <span
            className={`rounded px-1.5 py-0.5 font-mono-tech text-[10px] ${
              record.exit_code === 0
                ? "bg-emerald-500/15 text-emerald-300"
                : "bg-[#FF0F5B]/20 text-[#FF8FB4]"
            }`}
          >
            exit {record.exit_code}
          </span>
        )}
      </div>

      <div className="p-3 font-mono-tech text-[11px] leading-relaxed max-h-56 overflow-auto">
        {!record ? (
          <div className="text-zinc-500">No exec.jsonl entry at this step.</div>
        ) : (
          <>
            <div className="text-zinc-400 mb-2">
              <span className="text-[#FF0F5B]">$</span> {record.command} {(record.args ?? []).join(" ")}
            </div>
            {record.traceparent && (
              <div className="text-[10px] text-zinc-600 mb-2 truncate">
                TRACEPARENT={record.traceparent}
              </div>
            )}
            {record.stdout && <pre className="whitespace-pre-wrap">{renderANSI(record.stdout)}</pre>}
            {record.stderr && <pre className="whitespace-pre-wrap mt-1">{renderANSI(record.stderr)}</pre>}
          </>
        )}
      </div>
    </div>
  );
}
