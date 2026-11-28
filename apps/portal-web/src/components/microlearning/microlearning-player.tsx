"use client";
import { useState } from "react";
import { microlearningVideoSource } from "@/lib/microlearning-video";

export function MicrolearningPlayer({ itemId, url, title, initialPosition, maxPosition }: { itemId: string; url: string; title: string; initialPosition: number; maxPosition: number }) {
  const source = microlearningVideoSource(url, initialPosition);
  const [failed, setFailed] = useState(false);
  if (!source) return <p role="status" className="portal-copy mt-5">Tautan video belum dapat diputar. Materi teks tetap tersedia.</p>;
  function update(video: HTMLVideoElement) {
    if (!Number.isFinite(video.duration) || video.duration <= 0) return;
    window.dispatchEvent(new CustomEvent("tb-microlearning-position", { detail: { itemId, position: Math.min(maxPosition, Math.floor(video.currentTime)), progress: Math.min(100, Math.floor(video.currentTime / video.duration * 100)) } }));
  }
  return <div className="mt-5 space-y-3">{source.kind === "embed" ? <iframe src={source.url} title={`Video ${title}`} className="aspect-video w-full rounded-2xl bg-slate-950" loading="lazy" allow="encrypted-media; fullscreen; picture-in-picture" allowFullScreen referrerPolicy="strict-origin-when-cross-origin" /> : <video controls preload="metadata" src={source.url} className="aspect-video w-full rounded-2xl bg-slate-950" aria-label={`Video ${title}`} onLoadedMetadata={event => { const video = event.currentTarget; if (initialPosition > 0 && Number.isFinite(video.duration)) video.currentTime = Math.min(initialPosition, video.duration); }} onTimeUpdate={event => update(event.currentTarget)} onEnded={event => update(event.currentTarget)} onError={() => setFailed(true)}>Browser Anda belum mendukung pemutar ini.</video>}
    {failed && <p role="status" className="portal-copy">Video tidak dapat diputar langsung. Gunakan tautan sumber di bawah.</p>}
    <a href={url} target="_blank" rel="noopener noreferrer" className="portal-button-secondary text-sm">Buka sumber video di tab baru</a>
    {source.kind === "embed" && <p className="portal-copy text-sm">Untuk video YouTube/Vimeo, atur progres dan posisi pada panel belajar lalu simpan.</p>}
  </div>;
}
