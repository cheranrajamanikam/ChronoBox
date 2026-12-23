import { ArrowUpRight, Disc, GitBranch, PlayCircle } from "lucide-react";

interface HowItWorksSectionProps {
  onNavigate: (path: string) => void;
}

const CARDS = [
  {
    num: "01",
    title: "Record",
    icon: Disc,
    desc: "Wrap your agent process and export OTel gen_ai.* traces to :4318. Every SSE token, MCP call, stdout line, and file diff seals into one .cbox SQLite file.",
    snippet: "$ chronobox record --id etl-run -- python agent.py\nMerkle head: 4dafb86515c2… (42 steps sealed)",
  },
  {
    num: "02",
    title: "Replay",
    icon: PlayCircle,
    desc: "Re-execute any crash offline with bit-for-bit SSE frames and MCP JSON-RPC responses. Zero live API calls, zero flakiness, $0.00 spend.",
    snippet: "$ chronobox replay oom-kill-pandas-etl\n42/42 steps replayed · $0.00 cost (saved $0.92)",
  },
  {
    num: "03",
    title: "Fork & Diff",
    icon: GitBranch,
    desc: "Restore the exact disk snapshot at Step-K, inject a prompt, file edit, or mocked tool JSON, and compare Original vs. Forked trajectories side by side.",
    snippet: "$ chronobox fork --step 34 --file etl/ingest.py\nOUTCOME: resolved · Peak RSS 512MB → 214MB",
  },
];

export function HowItWorksSection({ onNavigate }: HowItWorksSectionProps) {
  return (
    <section id="how-it-works" className="bg-gallery-grid text-zinc-950 py-24 border-b border-zinc-200">
      <div className="mx-auto max-w-7xl px-6">
        <div className="mb-14 flex flex-col justify-between gap-6 md:flex-row md:items-end">
          <div>
            <span className="font-mono-tech text-xs font-semibold uppercase tracking-[0.22em] text-[#FF0F5B]">
              How It Works
            </span>
            <h2 className="font-display mt-3 text-4xl font-extrabold tracking-tight text-zinc-950 sm:text-5xl">
              Three Steps to Zero-Mystery Debugging
            </h2>
          </div>
          <button
            type="button"
            onClick={() => onNavigate("/studio")}
            className="inline-flex items-center gap-2 self-start rounded-full bg-zinc-950 px-5 py-2.5 text-xs font-semibold text-white hover:bg-[#FF0F5B] transition-colors cursor-pointer"
          >
            Try Interactive Studio
            <ArrowUpRight className="h-4 w-4" />
          </button>
        </div>

        <div className="flex gap-6 overflow-x-auto pb-4 snap-x snap-mandatory lg:grid lg:grid-cols-3 lg:overflow-visible">
          {CARDS.map(({ num, title, icon: Icon, desc, snippet }) => (
            <article
              key={num}
              className="min-w-[85%] snap-center rounded-3xl border border-white/10 bg-[#050507] p-8 text-white shadow-[0_28px_60px_-24px_rgba(5,5,7,0.45)] flex flex-col justify-between lg:min-w-0"
            >
              <div>
                <div className="mb-8 flex items-center justify-between">
                  <span className="font-display text-5xl font-extrabold text-white/15">{num}</span>
                  <div className="rounded-2xl border border-[#FF0F5B]/40 bg-[#FF0F5B]/15 p-3 text-[#FF0F5B]">
                    <Icon className="h-6 w-6" />
                  </div>
                </div>
                <h3 className="font-display text-2xl font-bold text-white">{title}</h3>
                <p className="mt-3 text-sm leading-relaxed text-zinc-400">{desc}</p>
              </div>
              <pre className="mt-8 overflow-x-auto rounded-2xl border border-white/10 bg-white/[0.03] p-4 font-mono-tech text-[11px] leading-relaxed text-[#FF9EC0]">
                {snippet}
              </pre>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
