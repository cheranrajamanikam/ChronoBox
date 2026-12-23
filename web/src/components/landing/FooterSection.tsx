import { ArrowUpRight } from "lucide-react";

interface FooterSectionProps {
  onNavigate: (path: string) => void;
}

export function FooterSection({ onNavigate }: FooterSectionProps) {
  return (
    <footer className="relative overflow-hidden bg-[#050507] pt-20 pb-0 text-zinc-400">
      <div className="relative z-10 mx-auto max-w-7xl px-6">
        <div className="flex flex-col justify-between gap-10 border-b border-white/[0.08] pb-14 md:flex-row md:items-end">
          <div>
            <div className="font-display text-2xl font-extrabold text-white">
              CHRONO<span className="text-crimson-glow">BOX</span>
            </div>
            <p className="mt-3 max-w-md text-sm text-zinc-500">
              Zero-API-key deterministic AI agent flight recorder, OTel gen_ai.* 2026 receiver, and
              time-travel sandbox debugger.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-4">
            <button
              type="button"
              onClick={() => onNavigate("/studio")}
              className="inline-flex items-center gap-2 rounded-full bg-[#FF0F5B] px-5 py-2.5 text-xs font-semibold text-white shadow-[0_0_24px_rgba(255,15,91,0.55)] hover:bg-[#FF2E74] transition-colors cursor-pointer"
            >
              Launch Time-Travel Studio
              <ArrowUpRight className="h-4 w-4" />
            </button>
            <a
              href="https://github.com/cheranrajamanikam/ChronoBox"
              target="_blank"
              rel="noreferrer"
              className="rounded-full border border-white/15 px-5 py-2.5 text-xs font-medium text-zinc-300 hover:border-white/30 hover:text-white transition-colors"
            >
              View on GitHub
            </a>
          </div>
        </div>

        <div className="flex flex-col items-center justify-between gap-3 py-6 text-xs text-zinc-600 sm:flex-row">
          <span>MIT Licensed · Built with Go 1.24+ &amp; React 19</span>
          <span className="font-mono-tech">go run ./cmd/chronobox serve</span>
        </div>
      </div>

      {/* Colossal cropped glowing crimson watermark */}
      <div
        aria-hidden="true"
        className="pointer-events-none select-none overflow-hidden text-center leading-[0.76] pt-2"
      >
        <span className="font-display inline-block text-[18vw] font-black tracking-[-0.05em] text-[#FF0F5B]/15 drop-shadow-[0_0_60px_rgba(255,15,91,0.35)]">
          CHRONOBOX
        </span>
      </div>
    </footer>
  );
}
