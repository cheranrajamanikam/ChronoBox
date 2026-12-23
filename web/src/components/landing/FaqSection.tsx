import { useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { Plus } from "lucide-react";

const FAQS = [
  {
    q: "Do I need an OpenAI, Anthropic, or Gemini API key to try ChronoBox?",
    a: "Zero API keys required. ChronoBox embeds 10 realistic multi-step .cbox crash bundles with full OTel spans, filesystem diffs, exec.jsonl logs, and cached cassettes so Studio launches instantly at $0 cost.",
  },
  {
    q: "How does the chained SHA-256 Merkle chain prove integrity?",
    a: "Each step seals H_n = SHA256(H_{n-1} || span_hash || fs_root || exec_hash) inside the pure-Go SQLite timeline. Modifying any span attribute, command output, or disk snapshot breaks verification immediately.",
  },
  {
    q: "How does ChronoBox correlate OS subprocesses to LLM tool calls?",
    a: "Every sandbox invocation automatically receives W3C TRACEPARENT and BAGGAGE environment variables, binding child process exec.jsonl records straight to parent gen_ai.execute_tool spans.",
  },
  {
    q: "Can I patch a file or tool response and re-run without paying tokens?",
    a: "Yes. Time-Travel Forking restores the exact CAS filesystem snapshot at Step-K, injects your prompt, file, or mocked tool JSON override, and runs a parallel branch with side-by-side trajectory diffs.",
  },
];

export function FaqSection() {
  const [openIdx, setOpenIdx] = useState<number | null>(0);

  return (
    <section id="faq" className="bg-gallery-grid text-zinc-950 py-24 border-b border-zinc-200">
      <div className="mx-auto max-w-3xl px-6">
        <div className="mb-12 text-center">
          <span className="font-mono-tech text-xs font-semibold uppercase tracking-[0.22em] text-[#FF0F5B]">
            FAQ
          </span>
          <h2 className="font-display mt-3 text-4xl font-extrabold tracking-tight text-zinc-950 sm:text-5xl">
            Technical Clarity
          </h2>
        </div>

        <div className="space-y-3">
          {FAQS.map((item, idx) => {
            const isOpen = openIdx === idx;
            return (
              <div key={item.q} className="rounded-2xl border border-zinc-200 bg-white shadow-sm overflow-hidden">
                <button
                  type="button"
                  aria-expanded={isOpen}
                  onClick={() => setOpenIdx(isOpen ? null : idx)}
                  className="flex w-full items-center justify-between gap-4 px-6 py-5 text-left font-display text-base font-bold text-zinc-900 cursor-pointer"
                >
                  <span>{item.q}</span>
                  <motion.span
                    animate={{ rotate: isOpen ? 45 : 0 }}
                    transition={{ type: "spring", stiffness: 260, damping: 22 }}
                    className={`shrink-0 rounded-full p-1 ${isOpen ? "bg-[#FF0F5B] text-white" : "bg-zinc-100 text-zinc-600"}`}
                  >
                    <Plus className="h-4 w-4" />
                  </motion.span>
                </button>
                <AnimatePresence initial={false}>
                  {isOpen && (
                    <motion.div
                      initial={{ height: 0, opacity: 0 }}
                      animate={{ height: "auto", opacity: 1 }}
                      exit={{ height: 0, opacity: 0 }}
                      transition={{ type: "spring", stiffness: 240, damping: 28 }}
                      className="overflow-hidden"
                    >
                      <p className="px-6 pb-5 text-sm leading-relaxed text-zinc-600">{item.a}</p>
                    </motion.div>
                  )}
                </AnimatePresence>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}
