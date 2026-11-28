"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { getEnrollmentProgressAction } from "@/app/actions/enrollments";
import type { EnrollmentApplication, EnrollmentProgress } from "@/types/enrollment";

export function CubaEnrollmentProgress({ item, onClose }: { item: EnrollmentApplication; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [data, setData] = useState<EnrollmentProgress>();
  const [error, setError] = useState<string>();
  const [busy, setBusy] = useState(true);
  const loading = useRef(false);
  const lastRead = useRef(0);
  const mounted = useRef(false);

  const load = useCallback(async () => {
    if (loading.current) return;
    loading.current = true;
    lastRead.current = Date.now();
    const result: { data?: EnrollmentProgress; error?: string } = await Promise.resolve()
      .then(() => getEnrollmentProgressAction(item.id))
      .catch(() => ({ error: "Permintaan progres terputus. Coba kembali." }));
    if (mounted.current) {
      setData(result.data);
      setError(result.error);
      setBusy(false);
    }
    loading.current = false;
  }, [item.id]);

  useEffect(() => {
    mounted.current = true;
    const element = dialog.current;
    element?.showModal();
    void load();
    const refresh = () => {
      if (document.visibilityState === "visible" && !loading.current && Date.now() - lastRead.current >= 2000) {
        setBusy(true);
        void load();
      }
    };
    window.addEventListener("focus", refresh);
    document.addEventListener("visibilitychange", refresh);
    return () => {
      mounted.current = false;
      element?.close();
      window.removeEventListener("focus", refresh);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, [load]);

  return <dialog ref={dialog} onCancel={onClose} aria-labelledby="enrollment-progress-title"
    className="m-auto w-[calc(100%-2rem)] max-w-xl max-h-[85vh] overflow-y-auto rounded-2xl bg-white p-6 text-slate-800 shadow-xl backdrop:bg-slate-950/60 dark:bg-slate-900 dark:text-slate-100">
    <div className="flex items-start justify-between gap-4">
      <div><h2 id="enrollment-progress-title" className="text-lg font-bold">Progres belajar Moodle</h2><p className="text-sm">{item.user_name} · {item.program_title}</p></div>
      <button type="button" className="admin-button-secondary" onClick={onClose} aria-label="Tutup progres peserta">Tutup</button>
    </div>
    <div className="mt-5 space-y-3" aria-live="polite" aria-busy={busy}>
      {busy && <p>Memuat progres terbaru…</p>}
      {error && <p role="alert">{error}</p>}
      {!busy && data && <>
        <p className="font-bold">Progres aktivitas: {data.progress_percent == null ? "Belum tersedia" : `${Math.round(data.progress_percent)}%`}</p>
        <p className="text-sm">{data.completed_courses}/{data.total_courses} course selesai formal · {data.enrolled_courses}/{data.total_courses} akses terkonfirmasi.</p>
        {data.provenance.state === "degraded" && <p className="text-sm text-yellow-700 dark:text-yellow-300">Sebagian data Moodle belum tersedia. Progres yang tidak diketahui tidak dihitung sebagai 0%.</p>}
        <ul className="space-y-3">{data.courses.map(course => <li key={course.moodle_course_id} className="rounded-lg border border-slate-200 p-3 dark:border-slate-700">
          <p className="font-semibold">{course.full_name || `Course #${course.moodle_course_id}`}</p>
          <p className="text-sm">{course.learner_state === "completed" ? "Selesai formal" : course.learner_state === "not_enrolled" ? "Belum terdaftar di Moodle" : "Belum selesai formal"} · Aktivitas {course.progress == null ? "belum tersedia" : `${Math.round(course.progress)}%`}</p>
        </li>)}</ul>
        <p className="text-xs text-slate-500 dark:text-slate-400">Sumber: Moodle · Diperiksa {new Date(data.provenance.checked_at).toLocaleString("id-ID")} · {data.provenance.state === "fresh" ? "Data segar" : "Degradasi parsial"}</p>
        <p className="text-xs">Aktivitas 100% belum berarti lulus. Moodle menentukan completion berdasarkan kriteria course; status pendaftaran tetap terpisah.</p>
      </>}
    </div>
    <button type="button" className="admin-button-primary mt-5" disabled={busy} onClick={() => { setBusy(true); void load(); }}>Perbarui progres</button>
  </dialog>;
}
