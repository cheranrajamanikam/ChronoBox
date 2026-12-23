import { ArrowUpRight } from "lucide-react";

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
            <svg viewBox="0 0 24 24" className="h-3.5 w-3.5 fill-current" aria-hidden="true">
              <path d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.11.79-.25.79-.55 0-.27-.01-1-.02-1.96-3.2.7-3.88-1.54-3.88-1.54-.52-1.33-1.28-1.69-1.28-1.69-1.05-.72.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.36.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.26.45-2.28 1.19-3.09-.12-.29-.52-1.46.11-3.05 0 0 .97-.31 3.18 1.18a11 11 0 0 1 5.79 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.76.11 3.05.74.81 1.19 1.83 1.19 3.09 0 4.41-2.69 5.39-5.25 5.67.41.35.78 1.05.78 2.12 0 1.53-.01 2.77-.01 3.15 0 .31.21.67.8.55C20.21 21.39 23.5 17.08 23.5 12 23.5 5.65 18.35.5 12 .5Z" />
            </svg>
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
