import React, { useState } from "react";
import { Check, Copy, Download, Upload, X } from "lucide-react";

export function UploadBundleModal({
  open,
  onClose,
  onUpload,
}: {
  open: boolean;
  onClose: () => void;
  onUpload: (file: File) => void;
}) {
  const [dragging, setDragging] = useState(false);
  if (!open) return null;

  const handleFiles = (files: FileList | null) => {
    if (!files || files.length === 0) return;
    onUpload(files[0]);
    onClose();
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-md" onClick={onClose}>
      <div className="glass-obsidian w-full max-w-md rounded-2xl p-6" onClick={(e) => e.stopPropagation()}>
        <div className="mb-4 flex items-center justify-between">
          <h3 className="font-display text-lg font-bold text-white">Upload .cbox Bundle</h3>
          <button type="button" onClick={onClose} className="text-zinc-400 hover:text-white cursor-pointer" aria-label="Close upload modal">
            <X className="h-4 w-4" />
          </button>
        </div>
        <label
          onDragOver={(e: React.DragEvent) => {
            e.preventDefault();
            setDragging(true);
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={(e: React.DragEvent) => {
            e.preventDefault();
            setDragging(false);
            handleFiles(e.dataTransfer.files);
          }}
          className={`flex flex-col items-center justify-center rounded-2xl border-2 border-dashed p-10 text-center transition-colors cursor-pointer ${
            dragging ? "border-[#FF0F5B] bg-[#FF0F5B]/10" : "border-white/15 bg-white/[0.02] hover:border-white/30"
          }`}
        >
          <Upload className="h-8 w-8 text-[#FF0F5B] mb-3" />
          <span className="text-sm font-medium text-white">Drop a Merkle-sealed .cbox file here</span>
          <span className="mt-1 text-xs text-zinc-500">or click to browse local storage</span>
          <input type="file" accept=".cbox,.sqlite,.db" className="hidden" onChange={(e) => handleFiles(e.target.files)} />
        </label>
      </div>
    </div>
  );
}

export function PostmortemModal({
  open,
  markdown,
  bundleId,
  onClose,
}: {
  open: boolean;
  markdown: string;
  bundleId: string;
  onClose: () => void;
}) {
  const [copied, setCopied] = useState(false);
  if (!open) return null;

  const copyText = async () => {
    try {
      await navigator.clipboard.writeText(markdown);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // clipboard unavailable in non-HTTPS test context
    }
  };

  const downloadMD = () => {
    const blob = new Blob([markdown], { type: "text/markdown;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${bundleId}-postmortem.md`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4 backdrop-blur-md" onClick={onClose}>
      <div className="glass-obsidian flex max-h-[85vh] w-full max-w-3xl flex-col rounded-2xl p-6" onClick={(e) => e.stopPropagation()}>
        <div className="mb-4 flex items-center justify-between gap-4">
          <div>
            <h3 className="font-display text-lg font-bold text-white">Automated Incident Postmortem</h3>
            <p className="font-mono-tech text-xs text-zinc-500">{bundleId}-postmortem.md</p>
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={copyText}
              className="inline-flex items-center gap-1.5 rounded-lg border border-white/15 px-3 py-1.5 text-xs text-zinc-200 hover:border-white/30 cursor-pointer"
            >
              {copied ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
              {copied ? "Copied" : "Copy"}
            </button>
            <button
              type="button"
              onClick={downloadMD}
              className="inline-flex items-center gap-1.5 rounded-lg bg-[#FF0F5B] px-3 py-1.5 text-xs font-semibold text-white hover:bg-[#FF2E74] cursor-pointer"
            >
              <Download className="h-3.5 w-3.5" />
              Export .md
            </button>
            <button type="button" onClick={onClose} className="text-zinc-400 hover:text-white p-1 cursor-pointer" aria-label="Close postmortem modal">
              <X className="h-4 w-4" />
            </button>
          </div>
        </div>
        <pre className="flex-1 overflow-auto rounded-xl border border-white/10 bg-[#050507] p-4 font-mono-tech text-xs leading-relaxed text-zinc-200 whitespace-pre-wrap">
          {markdown}
        </pre>
      </div>
    </div>
  );
}
