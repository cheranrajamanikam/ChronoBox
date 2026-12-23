import { useEffect, useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { ArrowUpRight, CheckCircle2, X } from "lucide-react";

interface MiniReplayModalProps {
  open: boolean;
  onClose: () => void;
  onLaunchStudio: () => void;
}

const PREVIEW_STEPS = [
  { step: 39, label: "execute_tool run_python", mem: "483.4 MB", status: "ok" },
  { step: 40, label: "chat planner", mem: "492.8 MB", status: "ok" },
  { step: 41, label: "execute_tool run_python", mem: "502.4 MB", status: "ok" },
  { step: 42, label: "CgroupOOMKillError (exit 137)", mem: "512.0 MB", status: "oom" },
];

export function MiniReplayModal({ open, onClose, onLaunchStudio }: MiniReplayModalProps) {
  const [cursor, setCursor] = useState(0);

  useEffect(() => {
    if (!open) return;
    setCursor(0);
    const id = window.setInterval(() => {
      setCursor((c) => (c < PREVIEW_STEPS.length ? c + 1 : c));
    }, 520);
    return () => window.clearInterval(id);
  }, [open]);

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-md"
          onClick={onClose}
        >
          <motion.div
            initial={{ opacity: 0, scale: 0.94, y: 12 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.94, y: 12 }}
            onClick={(e) => e.stopPropagation()}
            className="glass-crimson w-full max-w-xl rounded-2xl p-6"
          >
            <div className="mb-4 flex items-center justify-between">
              <div>
                <h3 className="font-display text-lg font-bold text-white">Deterministic $0 Replay Preview</h3>
                <p className="font-mono-tech text-xs text-[#FF9EC0]">
                  oom-kill-pandas-etl.cbox · SHA-256 MERKLE VERIFIED
                </p>
              </div>
              <button
                type="button"
                aria-label="Close replay preview"
                onClick={onClose}
                className="rounded-lg border border-white/10 p-1.5 text-zinc-400 hover:text-white cursor-pointer"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="space-y-2 rounded-xl border border-white/10 bg-[#050507] p-4 font-mono-tech text-xs">
              {PREVIEW_STEPS.map((s, idx) => {
                const visible = idx < cursor;
                const isOOM = s.status === "oom";
                return (
                  <div
                    key={s.step}
                    className={`flex items-center justify-between rounded-lg px-3 py-2 transition-opacity ${
                      visible ? "opacity-100" : "opacity-25"
                    } ${isOOM ? "bg-[#FF0F5B]/15 border border-[#FF0F5B]/40 text-[#FF9EC0]" : "bg-white/[0.03] text-zinc-300"}`}
                  >
                    <span>
                      <strong className="text-white">Step {s.step}</strong> · {s.label}
                    </span>
                    <span>{s.mem}</span>
                  </div>
                );
              })}
            </div>

            <div className="mt-5 flex items-center justify-between">
              <div className="inline-flex items-center gap-1.5 text-xs text-emerald-400">
                <CheckCircle2 className="h-4 w-4" />
                Replay cost: $0.00 (cached cassette)
              </div>
              <button
                type="button"
                onClick={onLaunchStudio}
                className="inline-flex items-center gap-1.5 rounded-full bg-[#FF0F5B] px-4 py-2 text-xs font-semibold text-white hover:bg-[#FF2E74] cursor-pointer"
              >
                Open Full Studio
                <ArrowUpRight className="h-3.5 w-3.5" />
              </button>
            </div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
