"use client";

import { useState } from "react";

export function MarkdownImage({ src, alt }: { src: string; alt: string }) {
  const [failed, setFailed] = useState(false);
  if (failed) return <p className="rounded-lg border border-[var(--portal-border)] bg-[var(--portal-panel-muted)] p-4 text-sm text-[var(--portal-muted)]">Gambar belum dapat dimuat{alt ? `: ${alt}` : "."}</p>;
  // eslint-disable-next-line @next/next/no-img-element
  return <img src={src} alt={alt} loading="lazy" className="mx-auto w-full max-w-3xl rounded-lg border border-[var(--portal-border)] object-contain shadow-md" onError={() => setFailed(true)} />;
}
