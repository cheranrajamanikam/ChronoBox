import { Box, Fingerprint, GitCompareArrows, Radar, TerminalSquare } from "lucide-react";
import { TiltGlassCard } from "../motion/TiltGlassCard";

const TILES = [
  {
    num: "01",
    title: "OTel gen_ai.* 2026 Native",
    desc: "Ingests invoke_agent, chat, execute_tool, agent-as-a-tool transfer targets, and tool exceptions directly on :4318/v1/traces.",
    icon: Radar,
  },
  {
    num: "02",
    title: "4-Signal Divergence Detector",
    desc: "Pinpoints exact Step-K across canonical prompt hash, tool JSON schema, process exit code, and filesystem Merkle root.",
    icon: GitCompareArrows,
  },
  {
    num: "03",
    title: "Tamper-Evident Merkle Chain",
    desc: "Pure-Go SQLite timeline chained with SHA-256 hashes over span, FS root, and exec.jsonl digests. Any out-of-band edit fails audit.",
    icon: Fingerprint,
  },
  {
    num: "04",
    title: "W3C TRACEPARENT Sandboxes",
    desc: "Portable local & pinned-digest Docker runners propagate TRACEPARENT/BAGGAGE so OS commands bind straight to parent spans.",
    icon: TerminalSquare,
  },
];

export function HubBentoSection() {
  return (
    <section className="relative bg-obsidian-grid border-b border-white/[0.06] py-24">
      <div className="mx-auto max-w-7xl px-6">
        <div className="mb-14 text-center">
          <span className="font-mono-tech text-xs uppercase tracking-[0.22em] text-[#FF7AA6]">
            Forensic Hub
          </span>
          <h2 className="font-display mt-3 text-4xl font-extrabold text-white sm:text-5xl">
            Everything Sealed Around the Timeline
          </h2>
        </div>

        <div className="grid gap-5 lg:grid-cols-3 lg:grid-rows-2">
          {/* Top-left */}
          <TiltGlassCard className="p-7">
            <div className="mb-4 flex items-center justify-between">
              <span className="font-mono-tech text-xs text-zinc-500">{TILES[0].num}</span>
              <Radar className="h-5 w-5 text-[#FF0F5B]" />
            </div>
            <h3 className="font-display text-lg font-bold text-white">{TILES[0].title}</h3>
            <p className="mt-2 text-sm text-zinc-400">{TILES[0].desc}</p>
          </TiltGlassCard>

          {/* Elevated Central 3D Crimson Hub spanning 2 rows */}
          <div className="lg:row-span-2">
            <TiltGlassCard
              crimson
              maxTilt={12}
              className="flex h-full flex-col items-center justify-center p-10 text-center bg-gradient-to-b from-[#FF0F5B]/35 via-[#3B081B]/75 to-[#09090C]"
            >
              <div className="mb-6 flex h-28 w-28 items-center justify-center rounded-[2rem] border border-white/25 bg-gradient-to-br from-[#FF0F5B] to-[#09090C] shadow-[0_0_70px_rgba(255,15,91,0.75)]">
                <Box className="h-12 w-12 text-white" />
              </div>
              <div className="font-mono-tech text-[11px] uppercase tracking-[0.2em] text-[#FF9EC0]">
                Single Binary · Zero Key
              </div>
              <h3 className="font-display mt-2 text-3xl font-extrabold text-white">
                .cbox Vault
              </h3>
              <p className="mt-3 max-w-xs text-sm text-zinc-300/90">
                Portable SQLite + CAS blob store + embedded 10-bundle offline engine. Opens in under 2 seconds anywhere.
              </p>
            </TiltGlassCard>
          </div>

          {/* Top-right */}
          <TiltGlassCard className="p-7">
            <div className="mb-4 flex items-center justify-between">
              <span className="font-mono-tech text-xs text-zinc-500">{TILES[1].num}</span>
              <GitCompareArrows className="h-5 w-5 text-[#FF0F5B]" />
            </div>
            <h3 className="font-display text-lg font-bold text-white">{TILES[1].title}</h3>
            <p className="mt-2 text-sm text-zinc-400">{TILES[1].desc}</p>
          </TiltGlassCard>

          {/* Bottom-left */}
          <TiltGlassCard className="p-7">
            <div className="mb-4 flex items-center justify-between">
              <span className="font-mono-tech text-xs text-zinc-500">{TILES[2].num}</span>
              <Fingerprint className="h-5 w-5 text-[#FF0F5B]" />
            </div>
            <h3 className="font-display text-lg font-bold text-white">{TILES[2].title}</h3>
            <p className="mt-2 text-sm text-zinc-400">{TILES[2].desc}</p>
          </TiltGlassCard>

          {/* Bottom-right */}
          <TiltGlassCard className="p-7">
            <div className="mb-4 flex items-center justify-between">
              <span className="font-mono-tech text-xs text-zinc-500">{TILES[3].num}</span>
              <TerminalSquare className="h-5 w-5 text-[#FF0F5B]" />
            </div>
            <h3 className="font-display text-lg font-bold text-white">{TILES[3].title}</h3>
            <p className="mt-2 text-sm text-zinc-400">{TILES[3].desc}</p>
          </TiltGlassCard>
        </div>
      </div>
    </section>
  );
}
