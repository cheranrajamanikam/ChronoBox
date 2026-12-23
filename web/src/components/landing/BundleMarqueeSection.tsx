import { ArrowUpRight } from "lucide-react";
import { OFFLINE_BUNDLES } from "../../offline/catalog";
import type { BundleMeta } from "../../types/chronobox";

interface BundleMarqueeSectionProps {
  onSelectBundle: (id: string, crashStep: number) => void;
}

function BundleCard({ bundle, onClick }: { bundle: BundleMeta; onClick: () => void }) {
  const sevColor =
    bundle.severity === "critical"
      ? "border-[#FF0F5B]/45 bg-[#FF0F5B]/15 text-[#FF8FB4]"
      : bundle.severity === "high"
        ? "border-amber-500/35 bg-amber-500/10 text-amber-300"
        : "border-sky-500/35 bg-sky-500/10 text-sky-300";

  return (
    <button
      type="button"
      onClick={onClick}
      className="group glass-obsidian w-[340px] shrink-0 rounded-2xl p-5 text-left transition-all hover:border-[#FF0F5B]/55 hover:-translate-y-1 cursor-pointer mx-2.5"
    >
      <div className="flex items-center justify-between gap-2 mb-3">
        <span className={`rounded-full border px-2.5 py-0.5 font-mono-tech text-[10px] uppercase ${sevColor}`}>
          {bundle.severity}
        </span>
        <span className="font-mono-tech text-[10px] text-zinc-500">
          Step {bundle.crash_step}/{bundle.step_count}
        </span>
      </div>
      <div className="font-display text-sm font-bold text-white group-hover:text-[#FF7AA6] transition-colors truncate">
        {bundle.title}
      </div>
      <div className="mt-1 font-mono-tech text-[11px] text-zinc-500 truncate">{bundle.id}.cbox</div>
      <div className="mt-4 flex items-center justify-between border-t border-white/[0.06] pt-3 text-[11px]">
        <span className="text-zinc-400">{bundle.exit_status}</span>
        <span className="inline-flex items-center gap-1 font-semibold text-[#FF0F5B]">
          Debug
          <ArrowUpRight className="h-3.5 w-3.5" />
        </span>
      </div>
    </button>
  );
}

export function BundleMarqueeSection({ onSelectBundle }: BundleMarqueeSectionProps) {
  const rowA = [...OFFLINE_BUNDLES.slice(0, 5), ...OFFLINE_BUNDLES.slice(0, 5)];
  const rowB = [...OFFLINE_BUNDLES.slice(5, 10), ...OFFLINE_BUNDLES.slice(5, 10)];

  return (
    <section id="bundles" className="overflow-hidden bg-[#050507] border-b border-white/[0.06] py-24">
      <div className="mx-auto max-w-7xl px-6 mb-12 flex flex-col items-center text-center">
        <span className="font-mono-tech text-xs uppercase tracking-[0.22em] text-[#FF7AA6]">
          10 Embedded .cbox Crash Bundles
        </span>
        <h2 className="font-display mt-3 text-4xl font-extrabold text-white sm:text-5xl">
          Click Any Crash. Land at Its Exact Step.
        </h2>
        <p className="mt-3 max-w-xl text-sm text-zinc-400">
          Every card opens ChronoBox Studio straight at the OOM, loop, truncation, or injection step — zero API keys required.
        </p>
      </div>

      <div className="marquee-wrapper space-y-5">
        <div className="animate-marquee-left">
          {rowA.map((b, i) => (
            <BundleCard key={`a-${b.id}-${i}`} bundle={b} onClick={() => onSelectBundle(b.id, b.crash_step)} />
          ))}
        </div>
        <div className="animate-marquee-right">
          {rowB.map((b, i) => (
            <BundleCard key={`b-${b.id}-${i}`} bundle={b} onClick={() => onSelectBundle(b.id, b.crash_step)} />
          ))}
        </div>
      </div>
    </section>
  );
}
