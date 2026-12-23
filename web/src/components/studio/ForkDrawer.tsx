import { useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { GitFork, Play, X } from "lucide-react";
import type { ForkPatch, ForkRequest } from "../../types/chronobox";

interface ForkDrawerProps {
  open: boolean;
  bundleId: string;
  defaultStep: number;
  recommendedFix?: string;
  defaultFilePath?: string;
  running: boolean;
  onClose: () => void;
  onSubmit: (req: ForkRequest) => void;
}

export function ForkDrawer({
  open,
  bundleId,
  defaultStep,
  recommendedFix,
  defaultFilePath,
  running,
  onClose,
  onSubmit,
}: ForkDrawerProps) {
  const [stepK, setStepK] = useState(defaultStep);
  const [patchType, setPatchType] = useState<ForkPatch["type"]>("prompt");
  const [promptText, setPromptText] = useState(
    recommendedFix || "Use streaming chunksize=50000 to stay under 512MB cgroup limit."
  );
  const [filePath, setFilePath] = useState(defaultFilePath || "config.yaml");
  const [fileContent, setFileContent] = useState("chunksize: 50000\nstrict_schema: true\n");
  const [toolName, setToolName] = useState("run_python");
  const [mockJSON, setMockJSON] = useState('{"status":"ok","rows_processed":4820100}');

  const handleRun = () => {
    const patch: ForkPatch =
      patchType === "prompt"
        ? { type: "prompt", message_append: promptText }
        : patchType === "file"
          ? { type: "file", file_path: filePath, file_content: fileContent }
          : { type: "tool_mock", tool_name: toolName, mock_result_json: mockJSON };

    onSubmit({
      bundle_id: bundleId,
      fork_step: stepK || defaultStep,
      label: `fork-${patchType}-step-${stepK || defaultStep}`,
      patches: [patch],
    });
  };

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          className="fixed inset-0 z-50 flex justify-end bg-black/65 backdrop-blur-sm"
          onClick={onClose}
        >
          <motion.aside
            initial={{ x: "100%" }}
            animate={{ x: 0 }}
            exit={{ x: "100%" }}
            transition={{ type: "spring", stiffness: 260, damping: 28 }}
            onClick={(e) => e.stopPropagation()}
            className="flex h-full w-full max-w-md flex-col border-l border-[#FF0F5B]/35 bg-[#08080C] p-6 shadow-2xl"
          >
            <div className="flex items-center justify-between border-b border-white/[0.08] pb-4">
              <div className="flex items-center gap-2">
                <GitFork className="h-5 w-5 text-[#FF0F5B]" />
                <div>
                  <h3 className="font-display text-base font-bold text-white">Time-Travel Fork</h3>
                  <p className="font-mono-tech text-[11px] text-zinc-500">Restore disk snapshot &amp; inject patch</p>
                </div>
              </div>
              <button type="button" onClick={onClose} className="text-zinc-400 hover:text-white cursor-pointer" aria-label="Close fork drawer">
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="mt-5 flex-1 space-y-5 overflow-y-auto">
              <div>
                <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                  Fork From Step K
                </label>
                <input
                  type="number"
                  min={1}
                  value={stepK}
                  onChange={(e) => setStepK(Number(e.target.value))}
                  className="w-full rounded-xl border border-white/15 bg-[#050507] px-3 py-2 font-mono-tech text-sm text-white focus:border-[#FF0F5B] focus:outline-none"
                />
              </div>

              <div>
                <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                  Patch Injection Type
                </label>
                <div className="grid grid-cols-3 gap-2">
                  {(["prompt", "file", "tool_mock"] as const).map((t) => (
                    <button
                      key={t}
                      type="button"
                      onClick={() => setPatchType(t)}
                      className={`rounded-xl border px-3 py-2 font-mono-tech text-[11px] transition-colors cursor-pointer ${
                        patchType === t
                          ? "border-[#FF0F5B] bg-[#FF0F5B]/15 text-white"
                          : "border-white/10 bg-white/[0.02] text-zinc-400 hover:text-white"
                      }`}
                    >
                      {t === "tool_mock" ? "Tool Mock" : t === "file" ? "File Edit" : "Prompt"}
                    </button>
                  ))}
                </div>
              </div>

              {patchType === "prompt" && (
                <div>
                  <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                    System / Directive Override
                  </label>
                  <textarea
                    rows={4}
                    value={promptText}
                    onChange={(e) => setPromptText(e.target.value)}
                    className="w-full rounded-xl border border-white/15 bg-[#050507] p-3 font-mono-tech text-xs text-zinc-100 focus:border-[#FF0F5B] focus:outline-none"
                  />
                </div>
              )}

              {patchType === "file" && (
                <div className="space-y-3">
                  <div>
                    <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                      Workspace File Path
                    </label>
                    <input
                      type="text"
                      value={filePath}
                      onChange={(e) => setFilePath(e.target.value)}
                      className="w-full rounded-xl border border-white/15 bg-[#050507] px-3 py-2 font-mono-tech text-xs text-white focus:border-[#FF0F5B] focus:outline-none"
                    />
                  </div>
                  <div>
                    <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                      Patched File Content
                    </label>
                    <textarea
                      rows={6}
                      value={fileContent}
                      onChange={(e) => setFileContent(e.target.value)}
                      className="w-full rounded-xl border border-white/15 bg-[#050507] p-3 font-mono-tech text-xs text-zinc-100 focus:border-[#FF0F5B] focus:outline-none"
                    />
                  </div>
                </div>
              )}

              {patchType === "tool_mock" && (
                <div className="space-y-3">
                  <div>
                    <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                      Tool Name
                    </label>
                    <input
                      type="text"
                      value={toolName}
                      onChange={(e) => setToolName(e.target.value)}
                      className="w-full rounded-xl border border-white/15 bg-[#050507] px-3 py-2 font-mono-tech text-xs text-white focus:border-[#FF0F5B] focus:outline-none"
                    />
                  </div>
                  <div>
                    <label className="block font-mono-tech text-[11px] uppercase text-zinc-400 mb-1.5">
                      Mocked JSON Response
                    </label>
                    <textarea
                      rows={5}
                      value={mockJSON}
                      onChange={(e) => setMockJSON(e.target.value)}
                      className="w-full rounded-xl border border-white/15 bg-[#050507] p-3 font-mono-tech text-xs text-zinc-100 focus:border-[#FF0F5B] focus:outline-none"
                    />
                  </div>
                </div>
              )}
            </div>

            <div className="mt-4 border-t border-white/[0.08] pt-4">
              <button
                type="button"
                disabled={running}
                onClick={handleRun}
                className="flex w-full items-center justify-center gap-2 rounded-xl bg-[#FF0F5B] py-3 text-xs font-semibold text-white shadow-[0_0_24px_rgba(255,15,91,0.5)] hover:bg-[#FF2E74] disabled:opacity-50 cursor-pointer"
              >
                <Play className="h-4 w-4" />
                {running ? "Running Parallel Branch…" : "Run Forked Branch ($0 Replay)"}
              </button>
            </div>
          </motion.aside>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
