"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";

import { ContentRating } from "@/components/engagement/content-rating";
import { PortalIcon } from "@/components/portal-icon";
import type { EngagementList, RatingSummary } from "@/lib/engagement/types";

type Props = {
  targetId: string;
  authenticated: boolean;
  initialSummary: RatingSummary;
};

function writeFailureMessage(kind: "bookmark" | "rating", status: number) {
  if (status === 401) return "Sesi Anda telah berakhir. Silakan masuk kembali.";
  if (status === 403) return "Permintaan ditolak oleh perlindungan keamanan. Muat ulang halaman lalu coba lagi.";
  if (status === 422) return kind === "rating" ? "Nilai harus berupa angka 1 sampai 5." : "Artikel ini tidak dapat disimpan.";
  if (status === 503) return "Layanan engagement sedang tidak tersedia. Silakan coba lagi.";
  return kind === "rating" ? "Penilaian belum tersimpan. Silakan coba lagi." : "Perubahan belum tersimpan. Silakan coba lagi.";
}

export function KnowledgeEngagement({ targetId, authenticated, initialSummary }: Props) {
  const router = useRouter();
  const [bookmarked, setBookmarked] = useState(false);
  const [bookmarkPending, setBookmarkPending] = useState(false);
  const [feedback, setFeedback] = useState("");
  const viewRecorded = useRef(false);
  const targetPath = `knowledge/${targetId}`;

  function signIn() {
    const callbackUrl = window.location.pathname.startsWith("/") ? window.location.pathname : "/knowledge";
    router.push(`/api/auth/signin?callbackUrl=${encodeURIComponent(callbackUrl)}`);
  }

  useEffect(() => {
    if (!authenticated) return;
    const controller = new AbortController();
    Promise.allSettled([
      fetch("/api/engagement/bookmarks", { cache: "no-store", signal: controller.signal }).then(async (response) => {
        if (!response.ok) throw new Error("bookmarks");
        const payload = await response.json() as EngagementList;
        setBookmarked(payload.data.some((item) => item.target_type === "knowledge" && item.target_id === targetId));
      }),

    ]);
    if (!viewRecorded.current) {
      viewRecorded.current = true;
      fetch(`/api/engagement/recent-views/${targetPath}`, { method: "PUT", signal: controller.signal }).catch(() => undefined);
    }
    return () => controller.abort();
  }, [authenticated, targetId, targetPath]);

  async function toggleBookmark() {
    if (!authenticated) { signIn(); return; }
    const previous = bookmarked;
    const next = !previous;
    setBookmarked(next);
    setBookmarkPending(true);
    setFeedback(next ? "Menyimpan artikel…" : "Menghapus dari tersimpan…");
    try {
      const response = await fetch(`/api/engagement/bookmarks/${targetPath}`, { method: next ? "PUT" : "DELETE" });
      if (!response.ok) throw new Error(writeFailureMessage("bookmark", response.status));
      setFeedback(next ? "Artikel tersimpan." : "Artikel dihapus dari daftar tersimpan.");
    } catch (error) {
      setBookmarked(previous);
      setFeedback(error instanceof Error ? error.message : writeFailureMessage("bookmark", 0));
    } finally { setBookmarkPending(false); }
  }


  return (
    <section className="portal-card mb-8 grid gap-6 p-5 sm:grid-cols-[auto_1fr] sm:items-center sm:p-6" aria-labelledby="knowledge-engagement-title">
      <div>
        <p className="portal-eyebrow">Simpan untuk nanti</p>
        <h2 id="knowledge-engagement-title" className="mt-2 text-lg font-black text-slate-900">Kelola artikel ini</h2>
        <button type="button" className={`mt-4 ${bookmarked ? "portal-button-primary" : "portal-button-secondary"}`} aria-pressed={bookmarked} aria-label={bookmarked ? "Hapus artikel dari tersimpan" : "Simpan artikel"} disabled={bookmarkPending} onClick={toggleBookmark}>
          <PortalIcon name="bookmark" className={`mr-2 h-4 w-4 ${bookmarked ? "fill-current" : ""}`} />
          {bookmarkPending ? "Memproses…" : bookmarked ? "Tersimpan" : "Simpan"}
        </button>
      </div>
      <ContentRating key={targetId} targetType="knowledge" targetId={targetId} authenticated={authenticated} initialSummary={initialSummary} label="Nilai kegunaan artikel" />
      <p className="text-sm text-[var(--portal-muted)] sm:col-span-2" role="status">{feedback}</p>
    </section>
  );
}
