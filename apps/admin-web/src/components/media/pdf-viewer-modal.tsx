"use client";

import React, { useEffect, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import { AdminIcon } from "@/components/admin-icon";

const emptySubscribe = () => () => {};

interface PdfViewerModalProps {
  isOpen: boolean;
  assetId: string | null;
  filename?: string | null;
  onClose: () => void;
}

export function PdfViewerModal({
  isOpen,
  assetId,
  filename,
  onClose,
}: PdfViewerModalProps) {
  const [copied, setCopied] = useState(false);
  const [loadedAssetId, setLoadedAssetId] = useState<string | null>(null);
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  const isLoading = loadedAssetId !== assetId;

  useEffect(() => {
    if (!isOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        onClose();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [isOpen, onClose, assetId]);

  if (!isOpen || !assetId || !mounted) return null;

  const pdfUrl = `/api/bff/media/${assetId}/content`;
  const displayName = filename || "Dokumen PDF";

  const handleCopyUrl = async () => {
    try {
      const absoluteUrl = `${window.location.origin}${pdfUrl}`;
      await navigator.clipboard.writeText(absoluteUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback
    }
  };

  return createPortal(
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="pdf-viewer-title"
      className="fixed inset-0 z-[100] flex items-center justify-center p-3 sm:p-6 bg-slate-950/75 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        className="w-full max-w-5xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden flex flex-col max-h-[92vh] transition-all"
        onClick={(e) => e.stopPropagation()}
        onMouseDown={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="border-b border-slate-100 dark:border-slate-800 p-4 sm:p-5 flex items-center justify-between gap-3 bg-slate-50/50 dark:bg-slate-800/40">
          <div className="flex items-center gap-3 min-w-0">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-sky-600 text-white shadow-sm">
              <AdminIcon name="file" className="h-5 w-5 stroke-[2]" />
            </div>
            <div className="min-w-0">
              <div className="flex items-center gap-2">
                <h3
                  id="pdf-viewer-title"
                  className="truncate text-base font-extrabold text-slate-900 dark:text-white tracking-tight"
                  title={displayName}
                >
                  {displayName}
                </h3>
                <span className="cuba-badge cuba-badge-primary shrink-0 text-[10px]">
                  PDF
                </span>
              </div>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Pratinjau berkas dokumen terproteksi MinIO
              </p>
            </div>
          </div>

          {/* Action Toolbar */}
          <div className="flex items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={handleCopyUrl}
              className="hidden sm:inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-3 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-700 transition"
              title="Salin tautan ke clipboard"
            >
              <AdminIcon name={copied ? "check" : "code"} className="h-3.5 w-3.5" />
              <span>{copied ? "Tersalin!" : "Salin URL"}</span>
            </button>

            <a
              href={pdfUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-3 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-700 transition"
              title="Buka di tab baru"
            >
              <AdminIcon name="external" className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">Tab Baru</span>
            </a>

            <button
              type="button"
              onClick={onClose}
              className="rounded-xl p-2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition"
              aria-label="Tutup pratinjau"
            >
              <AdminIcon name="x" className="h-5 w-5" />
            </button>
          </div>
        </div>

        {/* Viewer Body */}
        <div className="relative flex-1 bg-slate-100 dark:bg-slate-950 p-2 sm:p-4 min-h-[55vh] max-h-[75vh] flex items-center justify-center overflow-hidden">
          {isLoading && (
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-slate-100/90 dark:bg-slate-950/90 z-10">
              <div className="h-8 w-8 animate-spin rounded-full border-2 border-sky-600 border-t-transparent" />
              <p className="text-xs font-semibold text-slate-500 dark:text-slate-400">
                Memuat dokumen PDF…
              </p>
            </div>
          )}

          <iframe
            key={assetId}
            src={`${pdfUrl}#toolbar=1&navpanes=0`}
            title={`Pratinjau ${displayName}`}
            className="h-full w-full rounded-xl border border-slate-200 dark:border-slate-800 bg-white shadow-inner"
            onLoad={() => setLoadedAssetId(assetId)}
          />
        </div>

        {/* Footer */}
        <div className="border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 p-3 sm:p-4 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
          <p className="hidden sm:block">
            Tekan <kbd className="rounded border border-slate-300 bg-white px-1.5 py-0.5 text-[10px] font-bold text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">Esc</kbd> atau klik di luar untuk menutup
          </p>
          <div className="flex items-center gap-2 ml-auto">
            <a
              href={pdfUrl}
              download={displayName}
              className="rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 px-4 py-2 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-700 transition"
            >
              Unduh PDF
            </a>
            <button
              type="button"
              onClick={onClose}
              className="rounded-xl bg-sky-600 px-4 py-2 text-xs font-bold text-white shadow-sm hover:bg-sky-500 transition"
            >
              Tutup Pratinjau
            </button>
          </div>
        </div>
      </div>
    </div>,
    document.body
  );
}
