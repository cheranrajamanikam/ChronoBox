import { RollUpCounter } from "../motion/MotionPrimitives";

const FLOATING_BADGES = [
  { label: "SHA-256 Verified", pos: "top-6 left-4 sm:left-16" },
  { label: "$0 Replay Cost", pos: "top-10 right-4 sm:right-20" },
  { label: "OTel gen_ai.* 2026", pos: "bottom-8 left-6 sm:left-28" },
  { label: "Step-Exact Fork", pos: "bottom-6 right-6 sm:right-24" },
];

export function MegaCounterSection() {
  return (
    <section className="relative overflow-hidden bg-gallery-grid border-b border-zinc-200 py-28 sm:py-36">
      <div className="relative mx-auto max-w-6xl px-6 text-center">
        {FLOATING_BADGES.map((b) => (
          <div
            key={b.label}
            className={`hidden md:inline-flex items-center gap-1.5 rounded-full border border-zinc-300/80 bg-white/85 px-3.5 py-1.5 font-mono-tech text-[11px] font-medium text-zinc-700 shadow-sm backdrop-blur-md absolute ${b.pos}`}
          >
            <span className="h-1.5 w-1.5 rounded-full bg-[#FF0F5B]" />
            {b.label}
          </div>
        ))}

        <p className="font-mono-tech text-xs font-semibold uppercase tracking-[0.26em] text-zinc-500">
          Deterministic Steps Replayed at Zero API Spend
        </p>
        <div className="font-display mt-5 text-6xl font-extrabold tracking-tight text-[#FF0F5B] sm:text-8xl lg:text-[116px] leading-none">
          <RollUpCounter target={1048576} suffix="+" />
        </div>
        <p className="mx-auto mt-6 max-w-xl text-sm text-zinc-600 sm:text-base">
          Every span, SSE frame, MCP payload, and filesystem Merkle root verified bit-for-bit
          without touching a single live GPU or LLM token.
        </p>
      </div>
    </section>
  );
}
