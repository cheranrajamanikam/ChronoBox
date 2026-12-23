const ECOSYSTEM = [
  "OpenTelemetry",
  "Docker",
  "MCP",
  "SQLite",
  "Go",
  "Python",
  "LangGraph",
  "OpenAI",
  "Anthropic",
  "Gemini",
];

export function TrustStrip() {
  return (
    <section className="border-b border-white/[0.06] bg-[#050507] py-10">
      <div className="mx-auto max-w-7xl px-6">
        <p className="mb-6 text-center font-mono-tech text-[11px] uppercase tracking-[0.22em] text-zinc-500">
          Built for modern agent infrastructure
        </p>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-5 lg:grid-cols-10">
          {ECOSYSTEM.map((name) => (
            <div
              key={name}
              className="flex h-11 items-center justify-center rounded-xl border border-white/[0.06] bg-white/[0.02] px-2 font-display text-xs font-semibold text-zinc-400 hover:border-[#FF0F5B]/35 hover:text-white transition-colors"
            >
              {name}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
