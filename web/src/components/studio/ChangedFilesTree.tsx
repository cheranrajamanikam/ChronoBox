import { FileCode2 } from "lucide-react";
import type { FileDiff } from "../../types/chronobox";

interface ChangedFilesTreeProps {
  diffs: FileDiff[];
  selectedPath?: string;
  onSelect: (diff: FileDiff) => void;
}

export function ChangedFilesTree({ diffs, selectedPath, onSelect }: ChangedFilesTreeProps) {
  const pillStyle = (change: FileDiff["change_type"]) => {
    if (change === "added") return "border-emerald-500/35 bg-emerald-500/10 text-emerald-300";
    if (change === "deleted") return "border-[#FF0F5B]/45 bg-[#FF0F5B]/15 text-[#FF8FB4]";
    return "border-amber-500/35 bg-amber-500/10 text-amber-300";
  };

  return (
    <div className="rounded-xl border border-white/[0.08] bg-[#09090D] overflow-hidden">
      <div className="flex items-center justify-between border-b border-white/[0.06] px-3 py-2 font-mono-tech text-[11px] font-semibold text-zinc-200">
        <span>Changed Files ({diffs.length})</span>
        <span className="text-[10px] text-zinc-500">CAS SHA-256</span>
      </div>
      <div className="p-2 space-y-1">
        {diffs.length === 0 ? (
          <div className="px-2 py-3 text-xs text-zinc-500">No filesystem mutations recorded.</div>
        ) : (
          diffs.map((d) => {
            const active = d.path === selectedPath;
            return (
              <button
                key={`${d.step_index}-${d.path}`}
                type="button"
                onClick={() => onSelect(d)}
                className={`flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition-colors cursor-pointer ${
                  active ? "bg-[#FF0F5B]/15 border border-[#FF0F5B]/40 text-white" : "hover:bg-white/[0.04] text-zinc-300"
                }`}
              >
                <span className="flex items-center gap-2 min-w-0">
                  <FileCode2 className="h-3.5 w-3.5 text-[#FF0F5B] shrink-0" />
                  <span className="font-mono-tech truncate">{d.path}</span>
                </span>
                <span className="flex items-center gap-1.5 shrink-0">
                  <span className={`rounded border px-1.5 py-0.5 font-mono-tech text-[9px] uppercase ${pillStyle(d.change_type)}`}>
                    {d.change_type === "added" ? "A" : d.change_type === "deleted" ? "D" : "M"}
                  </span>
                  <span className="font-mono-tech text-[10px] text-emerald-400">+{d.additions}</span>
                  <span className="font-mono-tech text-[10px] text-[#FF7AA6]">-{d.deletions}</span>
                </span>
              </button>
            );
          })
        )}
      </div>
    </div>
  );
}
