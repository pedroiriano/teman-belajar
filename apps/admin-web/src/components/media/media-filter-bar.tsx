"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { CubaSelect2 } from "@/components/cuba-select2";

export function MediaFilterBar({
  initialQuery = "",
  initialKind = "all",
}: {
  initialQuery?: string;
  initialKind?: string;
}) {
  const [q, setQ] = useState(initialQuery);
  const [kind, setKind] = useState(initialKind);
  const router = useRouter();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const params = new URLSearchParams();
    if (q.trim()) params.set("q", q.trim());
    if (kind && kind !== "all") params.set("kind", kind);
    router.push(`/dashboard/media?${params.toString()}`);
  };

  return (
    <form
      onSubmit={handleSubmit}
      className="admin-card grid gap-3 p-4 sm:p-5 sm:grid-cols-[1fr_220px_auto] rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-sm items-center"
    >
      <div>
        <label htmlFor="media-search" className="sr-only">
          Cari media
        </label>
        <input
          id="media-search"
          name="q"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          className="admin-input"
          placeholder="Cari nama tampilan, nama asli, atau judul…"
        />
      </div>
      <div>
        <CubaSelect2
          id="media-kind-filter"
          value={kind}
          onChange={setKind}
          options={[
            { value: "all", label: "Semua jenis" },
            { value: "image", label: "Gambar" },
            { value: "video", label: "Video" },
            { value: "document", label: "Dokumen PDF" },
          ]}
          placeholder="Pilih jenis media"
          clearable={false}
        />
      </div>
      <button type="submit" className="admin-button !py-2.5 !px-4 shadow-sm font-bold text-xs h-10">
        Terapkan filter
      </button>
    </form>
  );
}
