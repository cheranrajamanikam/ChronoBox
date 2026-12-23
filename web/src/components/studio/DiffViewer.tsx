import { useState } from "react";
import type { FileDiff } from "../../types/chronobox";

interface DiffViewerProps {
  diff?: FileDiff;
}

export function DiffViewer({ diff }: DiffViewerProps) {
  const [view, setView] = useState<"unified" | "split">("unified");

  if (!diff) {
    return (
      <div className="rounded-xl border border-white/[0.08] bg-[#09090D] p-5 text-xs text-zinc-500">
        Select a modified file to inspect its unified or split hunk diff.
      </div>
    );
  }

  const allLines = diff.hunks?.flatMap((h) => h.lines) ?? [];
  const dels = allLines.filter((l) => l.type !== "add");
  const adds = allLines.filter((l) => l.type !== "del");

  return (
    <div className="rounded-xl border border-white/[0.08] bg-[#09090D] overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-white/[0.06] px-3 py-2">
        <div className="font-mono-tech text-[11px] font-semibold text-white truncate">
          {diff.path}{" "}
          <span className="text-zinc-500 font-normal">(Step {diff.step_index})</span>
        </div>
        <div className="inline-flex rounded-lg border border-white/10 bg-[#050507] p-0.5 text-[10px] font-mono-tech">
          <button
            type="button"
            onClick={() => setView("unified")}
            className={`rounded px-2 py-0.5 cursor-pointer ${
              view === "unified" ? "bg-[#FF0F5B] text-white" : "text-zinc-400 hover:text-white"
            }`}
          >
            Unified
          </button>
          <button
            type="button"
            onClick={() => setView("split")}
            className={`rounded px-2 py-0.5 cursor-pointer ${
              view === "split" ? "bg-[#FF0F5B] text-white" : "text-zinc-400 hover:text-white"
            }`}
          >
            Split
          </button>
        </div>
      </div>

      {view === "unified" ? (
        <div className="max-h-72 overflow-auto bg-[#050507] font-mono-tech text-[11px] leading-relaxed">
          {diff.hunks?.map((h, hi) => (
            <div key={hi}>
              <div className="bg-sky-500/10 px-3 py-1 text-sky-300 border-y border-white/[0.04]">
                {h.header}
              </div>
              {h.lines.map((ln, li) => (
                <div
                  key={li}
                  className={`flex gap-3 px-3 py-0.5 ${
                    ln.type === "add"
                      ? "bg-emerald-500/12 text-emerald-200"
                      : ln.type === "del"
                        ? "bg-[#FF0F5B]/15 text-[#FFB3CC]"
                        : "text-zinc-400"
                  }`}
                >
                  <span className="w-6 shrink-0 select-none text-right text-zinc-600">
                    {ln.type === "add" ? "+" : ln.type === "del" ? "-" : " "}
                  </span>
                  <span className="whitespace-pre-wrap break-all">{ln.content}</span>
                </div>
              ))}
            </div>
          ))}
        </div>
      ) : (
        <div className="grid max-h-72 grid-cols-2 divide-x divide-white/[0.06] overflow-auto bg-[#050507] font-mono-tech text-[11px]">
          <div>
            {dels.map((ln, idx) => (
              <div
                key={`d-${idx}`}
                className={`px-2.5 py-0.5 whitespace-pre-wrap break-all ${
                  ln.type === "del" ? "bg-[#FF0F5B]/15 text-[#FFB3CC]" : "text-zinc-500"
                }`}
              >
                {ln.content}
              </div>
            ))}
          </div>
          <div>
            {adds.map((ln, idx) => (
              <div
                key={`a-${idx}`}
                className={`px-2.5 py-0.5 whitespace-pre-wrap break-all ${
                  ln.type === "add" ? "bg-emerald-500/12 text-emerald-200" : "text-zinc-500"
                }`}
              >
                {ln.content}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
