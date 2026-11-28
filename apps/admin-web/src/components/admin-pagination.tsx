"use client";

import Link from "next/link";
import { useId } from "react";
import { CubaSelect2 } from "@/components/cuba-select2";
import { paginationRange } from "@/lib/table-presentation";

export interface AdminPaginationProps {
  page: number; pages: number; total: number; pageSize: number; pathname: string;
  query?: Record<string, string | number | undefined>; pageSizeOptions?: number[];
}

function numbers(page: number, pages: number): (number | "…")[] {
  if (pages <= 7) return Array.from({ length: pages }, (_, index) => index + 1);
  if (page <= 3) return [1, 2, 3, 4, "…", pages];
  if (page >= pages - 2) return [1, "…", pages - 3, pages - 2, pages - 1, pages];
  return [1, "…", page - 1, page, page + 1, "…", pages];
}

function clean(query: Record<string, string | number | undefined>) {
  return Object.fromEntries(Object.entries(query).filter(([, value]) => value !== undefined && value !== ""));
}

export function AdminPagination({ page, pages, total, pageSize, pathname, query = {}, pageSizeOptions = [10, 20, 50] }: AdminPaginationProps) {
  const { current, start, end } = paginationRange(page, pages, total, pageSize);
  const href = (next: number, size = pageSize) => ({ pathname, query: clean({ ...query, page: next, page_size: size }) });
  return <nav className="cuba-pagination admin-pagination" aria-label="Paginasi data">
    <p>Menampilkan {start}–{end} dari {total} data</p>
    <div className="admin-page-size"><span>Data per halaman</span>{pageSizeOptions.map((size) => <Link key={size} href={href(1, size)} scroll={false} aria-current={size === pageSize ? "true" : undefined} className={size === pageSize ? "is-active" : ""}>{size}</Link>)}</div>
    <div className="admin-pagination-controls">{current > 1 ? <Link className="admin-button-secondary !min-h-9 !px-3" href={href(current - 1)} scroll={false} rel="prev">Sebelumnya</Link> : <span className="admin-button-secondary !min-h-9 !px-3 opacity-50" aria-disabled="true">Sebelumnya</span>}<div className="admin-page-numbers">{numbers(current, pages).map((value, index) => value === "…" ? <span key={`ellipsis-${index}`} aria-hidden="true">…</span> : <Link key={value} href={href(value)} scroll={false} aria-label={`Halaman ${value}`} aria-current={value === current ? "page" : undefined} className={value === current ? "is-active" : ""}>{value}</Link>)}</div>{current < pages ? <Link className="admin-button-secondary !min-h-9 !px-3" href={href(current + 1)} scroll={false} rel="next">Berikutnya</Link> : <span className="admin-button-secondary !min-h-9 !px-3 opacity-50" aria-disabled="true">Berikutnya</span>}</div>
  </nav>;
}

export function AdminClientPagination({ page, pages, total, pageSize, onPageChange, onPageSizeChange, pageSizeOptions = [10, 20, 50] }: { page: number; pages: number; total: number; pageSize: number; onPageChange: (page: number) => void; onPageSizeChange?: (pageSize: number) => void; pageSizeOptions?: number[] }) {
  const sizeId = useId();
  const { current, start, end } = paginationRange(page, pages, total, pageSize);
  return <nav className="cuba-pagination admin-pagination" aria-label="Paginasi data">
    <p>Menampilkan {start}–{end} dari {total} data</p>
    {onPageSizeChange && (
      <div className="admin-page-size flex items-center gap-2">
        <span>Data per halaman</span>
        <div className="w-24">
          <CubaSelect2
            id={sizeId}
            placeholder="Data per halaman"
            value={String(pageSize)}
            onChange={(val) => { onPageSizeChange(Number(val)); onPageChange(1); }}
            options={pageSizeOptions.map((size) => ({
              value: String(size),
              label: String(size),
            }))}
            clearable={false}
          />
        </div>
      </div>
    )}
    <div className="admin-pagination-controls">
      <button type="button" className="admin-button-secondary !min-h-9 !px-3" disabled={current <= 1} onClick={() => onPageChange(current - 1)}>Sebelumnya</button>
      <div className="admin-page-numbers">{numbers(current, pages).map((value, index) => value === "…" ? <span key={`ellipsis-${index}`} aria-hidden="true">…</span> : <button type="button" key={value} aria-label={`Halaman ${value}`} aria-current={value === current ? "page" : undefined} className={value === current ? "is-active" : ""} onClick={() => onPageChange(value)}>{value}</button>)}</div>
      <button type="button" className="admin-button-secondary !min-h-9 !px-3" disabled={current >= pages} onClick={() => onPageChange(current + 1)}>Berikutnya</button>
    </div>
  </nav>;
}
