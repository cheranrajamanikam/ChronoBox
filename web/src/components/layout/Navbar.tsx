import { ArrowUpRight, Github } from "lucide-react";

interface NavbarProps {
  onNavigate: (path: string) => void;
}

export function Navbar({ onNavigate }: NavbarProps) {
  return (
    <header className="sticky top-0 z-50 border-b border-white/[0.06] bg-[#050507]/75 backdrop-blur-xl">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-6">
        <button
          type="button"
          onClick={() => onNavigate("/")}
          className="font-display flex items-center gap-2 text-lg font-extrabold tracking-tight text-white cursor-pointer"
        >
          <span className="inline-flex h-7 w-7 items-center justify-center rounded-lg border border-[#FF0F5B]/50 bg-[#FF0F5B]/15 shadow-[0_0_16px_rgba(255,15,91,0.45)]">
            <span className="h-2.5 w-2.5 rounded-sm bg-[#FF0F5B]" />
          </span>
          <span>
            CHRONO<span className="text-crimson-glow">BOX</span>
          </span>
        </button>

        <nav className="hidden md:flex items-center gap-7 text-sm text-zinc-400">
          <a href="#engine" className="hover:text-white transition-colors">Engine</a>
          <a href="#how-it-works" className="hover:text-white transition-colors">How It Works</a>
          <a href="#bundles" className="hover:text-white transition-colors">Crash Bundles</a>
          <a href="#faq" className="hover:text-white transition-colors">FAQ</a>
        </nav>

        <div className="flex items-center gap-3">
          <a
            href="https://github.com/cheranrajamanikam/ChronoBox"
            target="_blank"
            rel="noreferrer"
            className="hidden sm:inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-white/[0.03] px-3.5 py-1.5 text-xs font-medium text-zinc-300 hover:border-white/25 hover:text-white transition-colors"
          >
            <Github className="h-3.5 w-3.5" />
            GitHub
          </a>
          <button
            type="button"
            onClick={() => onNavigate("/studio")}
            className="group inline-flex items-center gap-2 rounded-full border border-[#FF0F5B]/40 bg-white/[0.06] py-1 pl-4 pr-1 text-xs font-semibold text-white backdrop-blur-md hover:bg-[#FF0F5B]/15 transition-all cursor-pointer"
          >
            <span>Launch Studio</span>
            <span className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-[#FF0F5B] text-white shadow-[0_0_16px_rgba(255,15,91,0.65)] transition-transform group-hover:rotate-45">
              <ArrowUpRight className="h-4 w-4" />
            </span>
          </button>
        </div>
      </div>
    </header>
  );
}
