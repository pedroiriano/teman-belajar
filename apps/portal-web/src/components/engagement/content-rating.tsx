"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { PortalIcon } from "@/components/portal-icon";
import type { RatingSummary } from "@/lib/engagement/types";

export function ContentRating({ targetType, targetId, authenticated, initialSummary, label }: {
  targetType: "knowledge" | "microlearning"; targetId: string; authenticated: boolean;
  initialSummary: RatingSummary; label: string;
}) {
  const router = useRouter();
  const [summary, setSummary] = useState(initialSummary);
  const [pending, setPending] = useState(false);
  const [loading, setLoading] = useState(authenticated);
  const [error, setError] = useState("");
  const [feedback, setFeedback] = useState("");
  const revision = useRef(0);
  const path = `/api/engagement/ratings/${targetType}/${targetId}`;
  const rating = summary.current_user_rating;

  useEffect(() => {
    if (!authenticated) return;
    const controller = new AbortController();
    const version = revision.current;
    fetch(path, { cache: "no-store", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(8000)]) })
      .then(async response => {
        if (!response.ok) throw new Error("rating unavailable");
        const data = await response.json() as RatingSummary;
        if (!controller.signal.aborted && revision.current === version) setSummary(data);
      })
      .catch(() => { if (!controller.signal.aborted) setError("Penilaian Anda belum dapat dimuat. Muat ulang halaman untuk mencoba kembali."); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [authenticated, path]);

  async function save(value?: number) {
    if (!authenticated) {
      router.push(`/api/auth/signin?callbackUrl=${encodeURIComponent(window.location.pathname)}`);
      return;
    }
    if (pending || loading) return;
    revision.current += 1;
    setPending(true); setError(""); setFeedback("");
    try {
      const response = await fetch(path, {
        method: value === undefined ? "DELETE" : "PUT",
        headers: value === undefined ? undefined : { "Content-Type": "application/json" },
        body: value === undefined ? undefined : JSON.stringify({ rating: value }),
        signal: AbortSignal.timeout(8000),
      });
      if (!response.ok) throw new Error(response.status === 401 ? "Sesi berakhir. Masuk kembali untuk menyimpan penilaian." : "Penilaian belum diperbarui. Silakan coba lagi.");
      const refreshed = response.status === 204 ? await fetch(path, { cache: "no-store", signal: AbortSignal.timeout(8000) }) : response;
      if (!refreshed.ok) throw new Error("Perubahan tersimpan, tetapi ringkasan belum dapat dimuat. Muat ulang halaman.");
      setSummary(await refreshed.json() as RatingSummary);
      setFeedback(value === undefined ? "Penilaian Anda telah dihapus." : `Penilaian ${value} dari 5 bintang tersimpan.`);
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : "Penilaian belum diperbarui. Silakan coba lagi.");
    } finally { setPending(false); }
  }

  return <div className="min-w-0">
    <fieldset disabled={pending || loading}>
      <legend className="text-sm font-bold text-[var(--portal-ink)]">{label}</legend>
      <div className="mt-3 flex flex-wrap items-center gap-2">
        {[1, 2, 3, 4, 5].map(value => <label key={value} className={`relative grid h-11 w-11 cursor-pointer place-items-center rounded-xl border focus-within:ring-2 focus-within:ring-teal-500 ${rating === value ? "border-teal-500 bg-teal-500/10" : "border-[var(--portal-border)] bg-[var(--portal-panel)]"}`}>
          <input className="sr-only" type="radio" name={`rating-${targetType}-${targetId}`} value={value} checked={rating === value} onChange={() => void save(value)} aria-label={`${value} dari 5 bintang`} />
          <PortalIcon name="star" className={`h-5 w-5 ${rating !== undefined && value <= rating ? "fill-current text-amber-600 dark:text-amber-400" : "text-[var(--portal-muted)]"}`} />
        </label>)}
      </div>
    </fieldset>
    <p className="mt-3 text-sm text-[var(--portal-muted)]">{summary.count > 0 ? `${summary.average.toFixed(1)} dari 5 · ${summary.count} penilaian` : "Belum ada penilaian"}</p>
    {rating !== undefined && <button type="button" className="portal-button-secondary mt-3 text-xs" disabled={pending || loading} onClick={() => void save()}>Hapus penilaian saya</button>}
    {loading && <p role="status" className="mt-2 text-xs text-[var(--portal-muted)]">Memuat penilaian Anda…</p>}
    {pending && <p role="status" className="mt-2 text-xs text-[var(--portal-muted)]">Menyimpan perubahan…</p>}
    {error && <p role="alert" className="mt-2 text-sm text-rose-700 dark:text-rose-300">{error}</p>}
    {feedback && <p role="status" className="mt-2 text-sm text-teal-700 dark:text-teal-300">{feedback}</p>}
    {!authenticated && <p className="mt-2 text-xs text-[var(--portal-muted)]">Masuk untuk menyimpan penilaian.</p>}
  </div>;
}
