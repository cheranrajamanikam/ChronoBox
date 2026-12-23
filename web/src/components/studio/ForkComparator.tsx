import { CheckCircle2, X } from "lucide-react";
import type { ForkResult } from "../../types/chronobox";

interface ForkComparatorProps {
  result: ForkResult;
  onClear: () => void;
}

export function ForkComparator({ result, onClear }: ForkComparatorProps) {
  const interesting = result.comparisons.filter((c) => c.status !== "identical").slice(0, 8);

  return (
    <section className="mx-4 mt-4 rounded-2xl border border-[#FF0F5B]/35 bg-[#0C080D] p-4 lg:mx-6">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-white/[0.08] pb-3">
        <div className="flex items-center gap-2.5">
          <span className="inline-flex items-center gap-1 rounded-full border border-emerald-500/35 bg-emerald-500/15 px-2.5 py-0.5 font-mono-tech text-[10px] font-semibold uppercase text-emerald-300">
            <CheckCircle2 className="h-3 w-3" /> {result.outcome}
          </span>
          <div>
            <div className="font-display text-sm font-bold text-white">
              Fork {result.fork_id} · Original vs. Forked (Step {result.fork_step})
            </div>
            <div className="font-mono-tech text-[11px] text-zinc-400">{result.diff_summary}</div>
          </div>
        </div>

        <div className="flex items-center gap-4">
          <div className="text-right font-mono-tech text-[11px]">
            <div className="text-emerald-300 font-bold">
              Replay Cost: $0.00 ({result.cost_delta.savings_percent.toFixed(0)}% saved)
            </div>
            <div className="text-zinc-500">
              {result.cost_delta.tokens_saved.toLocaleString()} tokens saved · head{" "}
              {result.forked_head_hash.slice(0, 10)}…
            </div>
          </div>
          <button
            type="button"
            onClick={onClear}
            aria-label="Dismiss fork comparison"
            className="rounded-lg border border-white/10 p-1.5 text-zinc-400 hover:text-white cursor-pointer"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      <div className="mt-3 overflow-x-auto">
        <table className="w-full text-left font-mono-tech text-[11px]">
          <thead>
            <tr className="text-zinc-500 border-b border-white/[0.06]">
              <th className="py-1.5 pr-3">Step</th>
              <th className="py-1.5 pr-3">Status</th>
              <th className="py-1.5 pr-3">Original Branch</th>
              <th className="py-1.5 pr-3">Forked Branch</th>
              <th className="py-1.5">RSS Delta</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-white/[0.04]">
            {interesting.map((row) => (
              <tr key={row.step_index}>
                <td className="py-2 pr-3 text-white font-semibold">#{row.step_index}</td>
                <td className="py-2 pr-3">
                  <span
                    className={`rounded px-1.5 py-0.5 text-[10px] uppercase ${
                      row.status === "resolved"
                        ? "bg-emerald-500/15 text-emerald-300"
                        : row.status === "patched"
                          ? "bg-[#FF0F5B]/20 text-[#FF8FB4]"
                          : "bg-amber-500/15 text-amber-300"
                    }`}
                  >
                    {row.status}
                  </span>
                </td>
                <td className="py-2 pr-3 text-zinc-400 max-w-xs truncate">
                  exit {row.original_exit} · {row.original_summary}
                </td>
                <td className="py-2 pr-3 text-emerald-200 max-w-xs truncate">
                  exit {row.forked_exit} · {row.forked_summary}
                </td>
                <td className="py-2 text-zinc-300">
                  {row.original_mem_mb.toFixed(0)} →{" "}
                  <span className="text-emerald-300">{row.forked_mem_mb.toFixed(0)} MB</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
