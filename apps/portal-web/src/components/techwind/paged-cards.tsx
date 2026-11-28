"use client";
import { Children, useId, useState, type ReactNode } from "react";

/** Pagination for already-returned bounded collections without extra API reads. */
export function PagedCards({ children, className, label = "Daftar materi" }: { children: ReactNode; className?: string; label?: string }) {
  const sizeId = useId();
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(12);
  const items = Children.toArray(children);
  const pages = Math.max(1, Math.ceil(items.length / size));
  const current = Math.min(page, pages);
  return <div>
    <div className={className}>{items.slice((current - 1) * size, current * size)}</div>
    {items.length > 0 && <nav className="mt-6 flex flex-wrap items-center justify-between gap-3" aria-label={`Paginasi ${label}`}>
      <p className="portal-copy text-xs" role="status">Menampilkan {(current - 1) * size + 1}–{Math.min(current * size, items.length)} dari {items.length} data</p>
      <label htmlFor={sizeId} className="flex items-center gap-2 text-xs font-bold">Data per halaman <select id={sizeId} className="rounded-md border px-3 py-2 text-sm" style={{color:"var(--portal-ink)",background:"var(--portal-panel)"}} value={size} onChange={event => {setSize(Number(event.target.value)); setPage(1);}}>{[12, 24, 48].map(value => <option key={value} value={value}>{value}</option>)}</select></label>
      {pages > 1 && <div className="flex items-center gap-2"><button type="button" className="portal-button-secondary" disabled={current <= 1} onClick={() => setPage(current - 1)}>Sebelumnya</button><span className="text-xs" aria-live="polite">{current}/{pages}</span><button type="button" className="portal-button-secondary" disabled={current >= pages} onClick={() => setPage(current + 1)}>Berikutnya</button></div>}
    </nav>}
  </div>;
}
