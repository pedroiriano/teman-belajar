"use client";
import { ContentRating } from "@/components/engagement/content-rating";
import type { RatingSummary } from "@/lib/engagement/types";

export function MicrolearningRating({ itemId, authenticated, initialSummary }: {
  itemId: string; authenticated: boolean; initialSummary?: RatingSummary;
}) {
  return <section className="mt-6 rounded-2xl border border-[var(--portal-border)] bg-[var(--portal-panel-muted)] p-5" aria-label="Rating Pembelajar">
    <h3 className="text-xs font-bold uppercase tracking-wider text-[var(--portal-ink)]">Rating Pembelajar</h3>
    <p className="my-3 text-xs text-[var(--portal-muted)]">Seberapa membantu materi ini bagi pemahaman Anda?</p>
    <ContentRating key={itemId} targetType="microlearning" targetId={itemId} authenticated={authenticated} initialSummary={initialSummary ?? { average: 0, count: 0 }} label="Penilaian materi" />
  </section>;
}
