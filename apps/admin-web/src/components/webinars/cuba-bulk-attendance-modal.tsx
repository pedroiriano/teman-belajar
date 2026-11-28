"use client";

import React, { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import { AdminIcon } from "@/components/admin-icon";
import { useCubaToast } from "@/components/cuba-toast";
import type { AdminWebinarAttendee } from "@/types/webinar";
import { updateAttendanceAction } from "@/app/actions/webinars";

const emptySubscribe = () => () => {};

interface CubaBulkAttendanceModalProps {
  isOpen: boolean;
  webinarId: number;
  webinarTitle: string;
  attendees: AdminWebinarAttendee[];
  onClose: () => void;
  onSuccess: (updatedUserIds: string[]) => void;
}

const EMAIL_REGEX = /[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/g;

function CubaBulkAttendanceDialog({
  webinarId,
  webinarTitle,
  attendees,
  onClose,
  onSuccess,
}: Omit<CubaBulkAttendanceModalProps, "isOpen">) {
  const toast = useCubaToast();

  const [inputMode, setInputMode] = useState<"file" | "paste">("file");
  const [csvRawText, setCsvRawText] = useState("");
  const [fileName, setFileName] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<"match" | "unmatched" | "already">("match");

  // Processing state
  const [isProcessing, setIsProcessing] = useState(false);
  const [processedCount, setProcessedCount] = useState(0);
  const [processTotal, setProcessTotal] = useState(0);
  const [processingTitle, setProcessingTitle] = useState("");
  const [resultSummary, setResultSummary] = useState<{
    succeeded: number;
    failed: number;
  } | null>(null);

  useEffect(() => {
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !isProcessing) {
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
  }, [isProcessing, onClose]);

  // Extract unique lowercase emails from csvRawText
  const extractedEmails = useMemo(() => {
    if (!csvRawText.trim()) return [];
    const matches = csvRawText.match(EMAIL_REGEX) || [];
    const unique = Array.from(new Set(matches.map((e) => e.toLowerCase().trim())));
    return unique;
  }, [csvRawText]);

  // Attendee map by lowercased email
  const attendeeByEmail = useMemo(() => {
    const map = new Map<string, AdminWebinarAttendee>();
    for (const a of attendees) {
      if (a.email) {
        map.set(a.email.toLowerCase().trim(), a);
      }
    }
    return map;
  }, [attendees]);

  // Matching categorization
  const analysis = useMemo(() => {
    const toMarkPresent: AdminWebinarAttendee[] = [];
    const alreadyAttended: AdminWebinarAttendee[] = [];
    const unmatchedEmails: string[] = [];

    for (const email of extractedEmails) {
      const attendee = attendeeByEmail.get(email);
      if (attendee) {
        const isAttended =
          attendee.attendance_state === "present" ||
          attendee.attendance_state === "attended";
        if (isAttended) {
          alreadyAttended.push(attendee);
        } else {
          toMarkPresent.push(attendee);
        }
      } else {
        unmatchedEmails.push(email);
      }
    }

    return {
      toMarkPresent,
      alreadyAttended,
      unmatchedEmails,
    };
  }, [extractedEmails, attendeeByEmail]);

  const handleFileUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setFileName(file.name);
    const reader = new FileReader();
    reader.onload = (event) => {
      const content = event.target?.result as string;
      setCsvRawText(content || "");
    };
    reader.readAsText(file);
  };

  const handleExecuteImport = async () => {
    const targetAttendees = analysis.toMarkPresent;
    if (targetAttendees.length === 0) {
      toast.warning("Tidak Ada Peserta", "Tidak ada peserta terdaftar baru yang perlu ditandai hadir.");
      return;
    }

    setIsProcessing(true);
    setProcessTotal(targetAttendees.length);
    setProcessedCount(0);

    let succeeded = 0;
    let failed = 0;
    const updatedUserIds: string[] = [];

    for (let i = 0; i < targetAttendees.length; i++) {
      const att = targetAttendees[i];
      const targetId = att.user_id || att.id || "";
      setProcessingTitle(att.name || att.email);
      setProcessedCount(i + 1);

      try {
        const res = await updateAttendanceAction(webinarId, targetId, "attended");
        if (res.success) {
          succeeded++;
          if (targetId) updatedUserIds.push(targetId);
        } else {
          failed++;
        }
      } catch {
        failed++;
      }
    }

    setIsProcessing(false);
    setResultSummary({ succeeded, failed });

    if (succeeded > 0) {
      onSuccess(updatedUserIds);
      toast.success(
        "Presensi Massal Berhasil",
        `${succeeded} peserta berhasil ditandai hadir ke sesi "${webinarTitle}".`
      );
    } else {
      toast.error(
        "Presensi Massal Gagal",
        "Terjadi kesalahan saat memperbarui presensi peserta."
      );
    }
  };

  return createPortal(
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="bulk-attendance-title"
      className="fixed inset-0 z-[100] flex items-center justify-center p-3 sm:p-6 bg-slate-950/75 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
      onClick={(e) => {
        if (!isProcessing && e.target === e.currentTarget) onClose();
      }}
      onMouseDown={(e) => {
        if (!isProcessing && e.target === e.currentTarget) onClose();
      }}
    >
      <div
        className="w-full max-w-2xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden flex flex-col max-h-[92vh] transition-all"
        onClick={(e) => e.stopPropagation()}
        onMouseDown={(e) => e.stopPropagation()}
      >
        {/* Modal Header */}
        <div className="border-b border-slate-100 dark:border-slate-800 p-4 sm:p-5 flex items-center justify-between gap-3 bg-slate-50/50 dark:bg-slate-800/40">
          <div className="flex items-center gap-3 min-w-0">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-sky-600 text-white shadow-sm">
              <AdminIcon name="upload" className="h-5 w-5 stroke-[2]" />
            </div>
            <div className="min-w-0">
              <div className="flex items-center gap-2">
                <h3
                  id="bulk-attendance-title"
                  className="truncate text-base font-extrabold text-slate-900 dark:text-white tracking-tight"
                >
                  Impor Presensi Massal CSV
                </h3>
                <span className="cuba-badge cuba-badge-primary shrink-0 text-[10px]">
                  Webinar
                </span>
              </div>
              <p className="text-xs text-slate-500 dark:text-slate-400 truncate">
                {webinarTitle}
              </p>
            </div>
          </div>

          {!isProcessing && (
            <button
              type="button"
              onClick={onClose}
              className="rounded-xl p-2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition"
              aria-label="Tutup dialog"
            >
              <AdminIcon name="x" className="h-5 w-5" />
            </button>
          )}
        </div>

        {/* Modal Body */}
        <div className="p-4 sm:p-6 space-y-5 overflow-y-auto flex-1">
          {/* Step 1: Input source selection */}
          {!resultSummary && !isProcessing && (
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <p className="text-xs font-bold text-slate-700 dark:text-slate-300">
                  Pilih Cara Memasukkan Data Presensi:
                </p>
                <div className="flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-800 p-1 bg-slate-100/60 dark:bg-slate-800/60 text-xs font-semibold">
                  <button
                    type="button"
                    onClick={() => setInputMode("file")}
                    className={`rounded-md px-3 py-1 transition ${
                      inputMode === "file"
                        ? "bg-white dark:bg-slate-700 text-sky-700 dark:text-sky-300 shadow-sm"
                        : "text-slate-500 hover:text-slate-900 dark:hover:text-white"
                    }`}
                  >
                    Unggah Berkas CSV
                  </button>
                  <button
                    type="button"
                    onClick={() => setInputMode("paste")}
                    className={`rounded-md px-3 py-1 transition ${
                      inputMode === "paste"
                        ? "bg-white dark:bg-slate-700 text-sky-700 dark:text-sky-300 shadow-sm"
                        : "text-slate-500 hover:text-slate-900 dark:hover:text-white"
                    }`}
                  >
                    Tempel Teks / Email
                  </button>
                </div>
              </div>

              {inputMode === "file" ? (
                <div className="rounded-xl border-2 border-dashed border-slate-300 dark:border-slate-700 bg-slate-50/50 dark:bg-slate-800/30 p-6 text-center hover:border-sky-500 transition">
                  <input
                    type="file"
                    accept=".csv,text/csv,text/plain"
                    onChange={handleFileUpload}
                    id="csv-file-input"
                    className="hidden"
                  />
                  <label
                    htmlFor="csv-file-input"
                    className="cursor-pointer flex flex-col items-center justify-center gap-2"
                  >
                    <div className="h-10 w-10 rounded-full bg-sky-100 dark:bg-sky-950/60 text-sky-600 dark:text-sky-400 flex items-center justify-center">
                      <AdminIcon name="upload" className="h-5 w-5" />
                    </div>
                    <div>
                      <p className="text-xs font-bold text-slate-800 dark:text-slate-200">
                        {fileName ? fileName : "Klik untuk memilih berkas CSV presensi"}
                      </p>
                      <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                        Mendukung laporan ekspor kehadiran Zoom, Google Meet, atau daftar email peserta (.csv)
                      </p>
                    </div>
                  </label>
                </div>
              ) : (
                <div className="space-y-1.5">
                  <label
                    htmlFor="csv-paste-textarea"
                    className="text-[11px] font-semibold text-slate-500 dark:text-slate-400"
                  >
                    Tempel teks CSV atau daftar alamat email (satu per baris atau dipisah koma):
                  </label>
                  <textarea
                    id="csv-paste-textarea"
                    rows={4}
                    value={csvRawText}
                    onChange={(e) => setCsvRawText(e.target.value)}
                    placeholder="Contoh:&#10;budi@example.com, hadir&#10;siti@example.com, hadir&#10;andi@example.com"
                    className="admin-input w-full text-xs font-mono"
                  />
                </div>
              )}
            </div>
          )}

          {/* Processing Progress */}
          {isProcessing && (
            <div className="space-y-4 py-6 text-center" role="status" aria-live="polite">
              <div className="flex items-center justify-center">
                <div className="h-12 w-12 animate-spin rounded-full border-4 border-sky-600 border-t-transparent" />
              </div>
              <div>
                <h4 className="text-sm font-bold text-slate-900 dark:text-white">
                  Menandai Kehadiran Peserta...
                </h4>
                <p className="text-xs text-slate-500 dark:text-slate-400 mt-1">
                  Memproses {processedCount} dari {processTotal}: <strong className="text-slate-800 dark:text-slate-200">{processingTitle}</strong>
                </p>
              </div>
              <div className="h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                <div
                  className="h-full rounded-full bg-sky-600 transition-all duration-300"
                  style={{
                    width: `${processTotal > 0 ? Math.round((processedCount / processTotal) * 100) : 0}%`,
                  }}
                />
              </div>
            </div>
          )}

          {/* Result Completed */}
          {resultSummary && (
            <div className="space-y-4 py-2">
              <div
                className={`rounded-xl p-4 text-xs ${
                  resultSummary.failed === 0
                    ? "bg-emerald-50 dark:bg-emerald-950/40 text-emerald-800 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800"
                    : "bg-yellow-50 dark:bg-yellow-950/40 text-yellow-800 dark:text-yellow-300 border border-yellow-200 dark:border-yellow-900/50"
                }`}
              >
                <div className="flex items-center gap-2 font-bold text-sm">
                  <AdminIcon
                    name={resultSummary.failed === 0 ? "check" : "alert"}
                    className="h-4 w-4 stroke-[2.5]"
                  />
                  <span>
                    {resultSummary.failed === 0
                      ? `Seluruh ${resultSummary.succeeded} peserta berhasil ditandai hadir!`
                      : `${resultSummary.succeeded} berhasil ditandai hadir, ${resultSummary.failed} gagal.`}
                  </span>
                </div>
                <p className="mt-1 text-xs leading-relaxed opacity-90">
                  Data presensi peserta telah disinkronisasikan ke pangkalan data webinar.
                </p>
              </div>
            </div>
          )}

          {/* Analysis & Preview Breakdown (Before execution) */}
          {!isProcessing && !resultSummary && extractedEmails.length > 0 && (
            <div className="space-y-3 pt-2 border-t border-slate-100 dark:border-slate-800">
              <p className="text-xs font-bold text-slate-800 dark:text-slate-200">
                Hasil Pemindaian Berkas ({extractedEmails.length} Alamat Email Terdeteksi):
              </p>

              {/* Metric badges */}
              <div className="grid grid-cols-3 gap-2 text-center text-xs">
                <button
                  type="button"
                  onClick={() => setActiveTab("match")}
                  className={`rounded-xl border p-2.5 transition ${
                    activeTab === "match"
                      ? "border-emerald-500 bg-emerald-50/70 dark:bg-emerald-950/40 text-emerald-800 dark:text-emerald-200 ring-2 ring-emerald-500/20"
                      : "border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/40 text-slate-600 dark:text-slate-400"
                  }`}
                >
                  <p className="text-[10px] font-semibold uppercase tracking-wider">Siap Hadir</p>
                  <p className="text-base font-black text-emerald-700 dark:text-emerald-300 mt-0.5">
                    {analysis.toMarkPresent.length}
                  </p>
                </button>

                <button
                  type="button"
                  onClick={() => setActiveTab("already")}
                  className={`rounded-xl border p-2.5 transition ${
                    activeTab === "already"
                      ? "border-sky-500 bg-sky-50/70 dark:bg-sky-950/40 text-sky-800 dark:text-sky-200 ring-2 ring-sky-500/20"
                      : "border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/40 text-slate-600 dark:text-slate-400"
                  }`}
                >
                  <p className="text-[10px] font-semibold uppercase tracking-wider">Sudah Hadir</p>
                  <p className="text-base font-black text-sky-700 dark:text-sky-300 mt-0.5">
                    {analysis.alreadyAttended.length}
                  </p>
                </button>

                <button
                  type="button"
                  onClick={() => setActiveTab("unmatched")}
                  className={`rounded-xl border p-2.5 transition ${
                    activeTab === "unmatched"
                      ? "border-yellow-500 bg-yellow-50/70 dark:bg-yellow-950/40 text-yellow-800 dark:text-yellow-200 ring-2 ring-yellow-500/20"
                      : "border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/40 text-slate-600 dark:text-slate-400"
                  }`}
                >
                  <p className="text-[10px] font-semibold uppercase tracking-wider">Tak Terdaftar</p>
                  <p className="text-base font-black text-yellow-700 dark:text-yellow-300 mt-0.5">
                    {analysis.unmatchedEmails.length}
                  </p>
                </button>
              </div>

              {/* Tab detail list */}
              <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/40 p-3 max-h-48 overflow-y-auto space-y-1.5 text-xs">
                {activeTab === "match" && (
                  analysis.toMarkPresent.length === 0 ? (
                    <p className="text-slate-400 text-center py-3 italic">
                      Tidak ada peserta baru yang perlu ditandai hadir.
                    </p>
                  ) : (
                    analysis.toMarkPresent.map((att, idx) => (
                      <div
                        key={att.id || idx}
                        className="flex items-center justify-between gap-2 py-1 border-b border-slate-200/60 dark:border-slate-800/60 last:border-0"
                      >
                        <div className="min-w-0">
                          <p className="truncate font-semibold text-slate-800 dark:text-slate-200">
                            {idx + 1}. {att.name || "Peserta"}
                          </p>
                          <p className="truncate text-[11px] text-slate-500">{att.email}</p>
                        </div>
                        <span className="cuba-badge cuba-badge-success text-[10px] shrink-0">
                          Akan Hadir
                        </span>
                      </div>
                    ))
                  )
                )}

                {activeTab === "already" && (
                  analysis.alreadyAttended.length === 0 ? (
                    <p className="text-slate-400 text-center py-3 italic">
                      Tidak ada peserta dalam daftar yang telah berstatus hadir sebelumnya.
                    </p>
                  ) : (
                    analysis.alreadyAttended.map((att, idx) => (
                      <div
                        key={att.id || idx}
                        className="flex items-center justify-between gap-2 py-1 border-b border-slate-200/60 dark:border-slate-800/60 last:border-0"
                      >
                        <div className="min-w-0">
                          <p className="truncate font-semibold text-slate-800 dark:text-slate-200">
                            {idx + 1}. {att.name || "Peserta"}
                          </p>
                          <p className="truncate text-[11px] text-slate-500">{att.email}</p>
                        </div>
                        <span className="cuba-badge cuba-badge-primary text-[10px] shrink-0">
                          Sudah Hadir
                        </span>
                      </div>
                    ))
                  )
                )}

                {activeTab === "unmatched" && (
                  analysis.unmatchedEmails.length === 0 ? (
                    <p className="text-slate-400 text-center py-3 italic">
                      Seluruh email di berkas cocok dengan daftar peserta terdaftar!
                    </p>
                  ) : (
                    <>
                      <p className="text-[11px] text-yellow-700 dark:text-yellow-400 mb-1">
                        ⚠️ Alamat email di bawah ini hadir di sesi namun belum terdaftar di platform untuk webinar ini:
                      </p>
                      {analysis.unmatchedEmails.map((email, idx) => (
                        <div
                          key={idx}
                          className="flex items-center justify-between gap-2 py-1 border-b border-slate-200/60 dark:border-slate-800/60 last:border-0 text-slate-600 dark:text-slate-400 font-mono text-[11px]"
                        >
                          <span className="truncate">{idx + 1}. {email}</span>
                          <span className="cuba-badge cuba-badge-neutral text-[10px] shrink-0">
                            Tidak Terdaftar
                          </span>
                        </div>
                      ))}
                    </>
                  )
                )}
              </div>
            </div>
          )}
        </div>

        {/* Modal Footer */}
        <div className="border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 p-4 flex items-center justify-between gap-2">
          {resultSummary ? (
            <button
              type="button"
              onClick={onClose}
              className="rounded-xl bg-slate-900 dark:bg-slate-100 px-5 py-2 text-xs font-bold text-white dark:text-slate-900 shadow hover:opacity-90 transition ml-auto"
            >
              Selesai
            </button>
          ) : (
            <>
              <button
                type="button"
                disabled={isProcessing}
                onClick={onClose}
                className="rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 px-4 py-2 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-700 transition disabled:opacity-50"
              >
                Batal
              </button>

              <button
                type="button"
                disabled={isProcessing || analysis.toMarkPresent.length === 0}
                onClick={handleExecuteImport}
                className="rounded-xl bg-sky-600 px-5 py-2 text-xs font-bold text-white shadow hover:bg-sky-500 transition disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-1.5"
              >
                <AdminIcon name="check" className="h-4 w-4" />
                <span>
                  Tandai {analysis.toMarkPresent.length} Peserta Hadir
                </span>
              </button>
            </>
          )}
        </div>
      </div>
    </div>,
    document.body
  );
}

export function CubaBulkAttendanceModal(props: CubaBulkAttendanceModalProps) {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);
  if (!props.isOpen || !mounted) return null;
  return <CubaBulkAttendanceDialog {...props} />;
}
