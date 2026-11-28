"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";
import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import {
  archiveTaxonomyTermAction,
  createTaxonomyTermAction,
  getTaxonomyAction,
} from "@/app/actions/discoverability";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { AdminIcon } from "@/components/admin-icon";
import { CubaSelect2 } from "@/components/cuba-select2";
import type { TaxonomyTerm } from "@/components/seo/types";

const emptySubscribe = () => () => {};

type Kind = "categories" | "tags";
type StatusFilter = "active" | "archived" | "all";

const termConfig: Record<Kind, {
  title: string;
  singular: string;
  copy: string;
}> = {
  categories: {
    title: "Kategori",
    singular: "kategori",
    copy: "Kelompok utama untuk mengklasifikasikan konten dan materi pembelajaran.",
  },
  tags: {
    title: "Tag",
    singular: "tag",
    copy: "Label kata kunci tambahan yang dapat dipakai ulang untuk mempermudah pencarian terkait.",
  },
};

const tableHeaders: ColumnHeader[] = [
  { key: "name", label: "Nama Istilah & Slug", sortable: true },
  { key: "description", label: "Deskripsi Istilah" },
  { key: "usage_count", label: "Digunakan", align: "center", width: "w-28", sortable: true },
  { key: "status", label: "Status", align: "center", width: "w-28" },
  { key: "actions", label: "Aksi", align: "right", width: "w-28" },
];

const statusOptions = [
  { value: "all", label: "Semua Status" },
  { value: "active", label: "Aktif" },
  { value: "archived", label: "Diarsipkan" },
];

const slugify = (value: string) =>
  value
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "");

export default function TaxonomyPage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  const [categories, setCategories] = useState<TaxonomyTerm[]>([]);
  const [tags, setTags] = useState<TaxonomyTerm[]>([]);
  const [activeKind, setActiveKind] = useState<Kind>("categories");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);

  // Table Filter & Pagination
  const [query, setQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("all");
  const [sortKey, setSortKey] = useState<string>("name");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("asc");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);

  // Create Modal State
  const [createModalOpen, setCreateModalOpen] = useState(false);
  const [formKind, setFormKind] = useState<Kind>("categories");
  const [formName, setFormName] = useState("");
  const [formSlug, setFormSlug] = useState("");
  const [formDesc, setFormDesc] = useState("");
  const [formError, setFormError] = useState("");

  // Archive Modal State
  const [archiveModalOpen, setArchiveModalOpen] = useState(false);
  const [termToArchive, setTermToArchive] = useState<{ kind: Kind; term: TaxonomyTerm } | null>(null);

  const errorRef = useRef<HTMLDivElement>(null);

  const applyTerms = useCallback((next: { categories: TaxonomyTerm[]; tags: TaxonomyTerm[] }) => {
    setCategories(next.categories);
    setTags(next.tags);
    setError("");
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    const result = await getTaxonomyAction(true);
    if (!result.success) setError(result.error || "Kategori dan tag belum dapat dimuat");
    else applyTerms(result.data);
    setLoading(false);
  }, [applyTerms]);

  useAdminLiveData(load);

  useEffect(() => {
    let active = true;
    void getTaxonomyAction(true).then((result) => {
      if (!active) return;
      if (!result.success) setError(result.error || "Kategori dan tag belum dapat dimuat");
      else applyTerms(result.data);
      setLoading(false);
    });
    return () => {
      active = false;
    };
  }, [applyTerms]);

  // Scroll lock for modals
  useEffect(() => {
    if (!createModalOpen && !archiveModalOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        setCreateModalOpen(false);
        setArchiveModalOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [createModalOpen, archiveModalOpen, busy]);

  // Metrics
  const activeCategoryCount = categories.filter((t) => t.status === "active").length;
  const activeTagCount = tags.filter((t) => t.status === "active").length;
  const totalUsages =
    categories.reduce((sum, c) => sum + (c.usage_count || 0), 0) +
    tags.reduce((sum, t) => sum + (t.usage_count || 0), 0);

  const activeTerms = activeKind === "categories" ? categories : tags;

  const handleSortChange = (key: string) => {
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("asc");
    }
  };

  const filteredTerms = useMemo(() => {
    const q = query.trim().toLowerCase();
    const list = activeTerms.filter((term) => {
      const matchStatus = statusFilter === "all" || term.status === statusFilter;
      const matchQuery =
        !q ||
        term.name.toLowerCase().includes(q) ||
        term.slug.toLowerCase().includes(q) ||
        (term.description || "").toLowerCase().includes(q);
      return matchStatus && matchQuery;
    });

    return list.sort((a, b) => {
      let cmp = 0;
      if (sortKey === "name") {
        cmp = a.name.localeCompare(b.name, "id");
      } else if (sortKey === "usage_count") {
        cmp = (a.usage_count || 0) - (b.usage_count || 0);
      }
      return sortDirection === "asc" ? cmp : -cmp;
    });
  }, [activeTerms, query, statusFilter, sortKey, sortDirection]);

  const pagedTerms = useMemo(() => {
    const start = (page - 1) * pageSize;
    return filteredTerms.slice(start, start + pageSize);
  }, [filteredTerms, page, pageSize]);

  const openCreateModal = () => {
    setFormKind(activeKind);
    setFormName("");
    setFormSlug("");
    setFormDesc("");
    setFormError("");
    setCreateModalOpen(true);
  };

  const triggerFormError = (msg: string) => {
    setFormError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  const handleCreateTerm = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formName.trim()) {
      triggerFormError("Nama istilah taksonomi wajib diisi.");
      return;
    }
    const finalSlug = formSlug.trim() || slugify(formName);
    if (!finalSlug) {
      triggerFormError("Slug istilah tidak valid.");
      return;
    }

    setBusy(true);
    setFormError("");

    const result = await createTaxonomyTermAction(formKind, {
      name: formName.trim(),
      slug: finalSlug,
      description: formDesc.trim(),
    });

    setBusy(false);

    if (!result.success) {
      triggerFormError(result.error || "Gagal membuat istilah baru.");
      return;
    }

    setCreateModalOpen(false);
    setNotice(`${termConfig[formKind].title} "${formName}" berhasil ditambahkan.`);
    await load();
  };

  const confirmArchive = (term: TaxonomyTerm) => {
    setTermToArchive({ kind: activeKind, term });
    setArchiveModalOpen(true);
  };

  const executeArchive = async () => {
    if (!termToArchive) return;
    setBusy(true);
    const result = await archiveTaxonomyTermAction(termToArchive.kind, termToArchive.term.id);
    setBusy(false);
    setArchiveModalOpen(false);

    if (!result.success) {
      setError(result.error || "Gagal mengarsipkan istilah.");
      return;
    }

    setNotice(`${termConfig[termToArchive.kind].title} "${termToArchive.term.name}" berhasil diarsipkan.`);
    setTermToArchive(null);
    await load();
  };

  return (
    <div className="admin-page space-y-6" data-cuba-page="taxonomy">
<ContentChangeRequestLink entityType="taxonomy_category" />
      {/* Top Breadcrumb & Live Context Bar */}
      <header className="admin-page-header">
        <div>
          <p className="admin-kicker">Struktur Penemuan Konten &amp; SEO</p>
          <h1 className="admin-page-title">Taksonomi (Kategori &amp; Tag)</h1>
          <p className="admin-page-copy">
            Siapkan istilah taksonomi baku dan tagar penelusuran agar mempermudah pengelompokan artikel, berita, modul, dan kursus di seluruh platform.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            onClick={openCreateModal}
            className="admin-button flex items-center gap-2 text-xs font-bold"
          >
            <AdminIcon name="plus" className="h-4 w-4" />
            Tambah Istilah Baru
          </button>
        </div>
      </header>

      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Kategori
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {categories.length}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Kelompok utama konten
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Kategori Aktif
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400">
            {activeCategoryCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Dapat dipilih di editor
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Tagar
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {tags.length}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Label kata kunci
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">
            Tagar Aktif
          </p>
          <p className="mt-1 text-2xl font-black text-emerald-600 dark:text-emerald-400">
            {activeTagCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Dapat dipakai penelusuran
          </p>
        </div>
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wider">
            Akumulasi Penggunaan
          </p>
          <p className="mt-1 text-2xl font-black text-slate-800 dark:text-slate-200 font-mono">
            {totalUsages} <span className="text-xs font-bold text-slate-500">kali</span>
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Terhubung di konten
          </p>
        </div>
      </div>

      {/* Global Notice Alert */}
      {notice && (
        <div
          role="status"
          className="rounded-xl border border-sky-300 bg-sky-50 p-4 text-sm font-bold text-sky-900 dark:border-sky-800 dark:bg-sky-950/40 dark:text-sky-300 flex items-center justify-between"
        >
          <span>{notice}</span>
          <button
            type="button"
            onClick={() => setNotice("")}
            className="text-xs text-sky-700 hover:text-sky-900 font-bold ml-4"
          >
            Tutup
          </button>
        </div>
      )}

      {error && (
        <div
          role="alert"
          className="rounded-xl border border-rose-300 bg-rose-50 p-4 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
        >
          {error}
        </div>
      )}

      {/* Tab Navigation Controls */}
      <div className="flex items-center gap-2 border-b border-slate-200 dark:border-slate-800 pb-2">
        <button
          type="button"
          onClick={() => {
            setActiveKind("categories");
            setPage(1);
          }}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeKind === "categories"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="folder" className="h-4 w-4" />
          Kategori Konten
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeKind === "categories"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {categories.length}
          </span>
        </button>

        <button
          type="button"
          onClick={() => {
            setActiveKind("tags");
            setPage(1);
          }}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeKind === "tags"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="book" className="h-4 w-4" />
          Tag &amp; Label Penelusuran
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeKind === "tags"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {tags.length}
          </span>
        </button>
      </div>

      {/* TAB CONTENT (AdminDataTable) */}
      <div className="space-y-4">
        <AdminDataTable
          title={`Daftar ${termConfig[activeKind].title}`}
          description={termConfig[activeKind].copy}
          itemCount={filteredTerms.length}
          headers={tableHeaders}
          searchQuery={query}
          onSearchChange={(q) => {
            setQuery(q);
            setPage(1);
          }}
          searchPlaceholder={`Cari nama ${termConfig[activeKind].singular} atau slug...`}
          statusFilter={statusFilter}
          statusOptions={statusOptions}
          onStatusFilterChange={(s) => {
            setStatusFilter(s as StatusFilter);
            setPage(1);
          }}
          sortKey={sortKey}
          sortDirection={sortDirection}
          onSortChange={handleSortChange}
          loading={loading}
          emptyState={`Tidak ada data ${termConfig[activeKind].singular} yang sesuai filter.`}
          page={page}
          pageSize={pageSize}
          total={filteredTerms.length}
          onPageChange={setPage}
          onPageSizeChange={(size) => {
            setPageSize(size);
            setPage(1);
          }}
        >
          {pagedTerms.map((term) => (
            <tr
              key={term.id}
              className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
            >
              {/* Nama & Slug */}
              <td className="py-3 px-4">
                <div className="font-bold text-slate-900 dark:text-white">
                  {term.name}
                </div>
                <div className="font-mono text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                  /{term.slug}
                </div>
              </td>

              {/* Deskripsi */}
              <td className="py-3 px-4 text-xs text-slate-600 dark:text-slate-300 max-w-sm truncate">
                {term.description || "—"}
              </td>

              {/* Jumlah Penggunaan */}
              <td className="py-3 px-4 text-center">
                <span className="inline-flex items-center gap-1 rounded-md bg-sky-50 px-2.5 py-0.5 text-xs font-bold text-sky-700 dark:bg-sky-950/60 dark:text-sky-300 border border-sky-200 dark:border-sky-900">
                  {term.usage_count || 0}
                </span>
              </td>

              {/* Status */}
              <td className="py-3 px-4 text-center">
                <span
                  className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                    term.status === "active" ? "cuba-badge-success" : "cuba-badge-neutral"
                  }`}
                >
                  {term.status === "active" ? "Aktif" : "Arsip"}
                </span>
              </td>

              {/* Aksi */}
              <td className="py-3 px-4 text-right">
                {term.status === "active" ? (
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => confirmArchive(term)}
                    className="rounded-lg p-1.5 text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition"
                    title="Arsipkan Istilah"
                  >
                    <AdminIcon name="trash" className="h-4 w-4" />
                  </button>
                ) : (
                  <span className="text-xs text-slate-400 italic">Arsip</span>
                )}
              </td>
            </tr>
          ))}
        </AdminDataTable>
      </div>

      {/* MODAL 1: TAMBAH ISTILAH BARU (Portal z-[100]) */}
      {mounted && createModalOpen && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setCreateModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-lg rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white space-y-4"
              onClick={(e) => e.stopPropagation()}
            >
              <div className="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
                <h3 className="text-base font-extrabold">
                  Tambah Istilah Taksonomi Baru
                </h3>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setCreateModalOpen(false)}
                  className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800"
                >
                  ✕
                </button>
              </div>

              <form onSubmit={handleCreateTerm} className="space-y-4 text-xs">
                <div>
                  <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                    Jenis Istilah <span className="text-rose-500">*</span>
                  </label>
                  <CubaSelect2
                    value={formKind}
                    onChange={(val) => setFormKind(val as Kind)}
                    options={[
                      { value: "categories", label: "Kategori Konten" },
                      { value: "tags", label: "Tag / Label Kata Kunci" },
                    ]}
                  />
                </div>

                <div>
                  <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                    Nama {termConfig[formKind].title} <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="text"
                    placeholder={`Contoh: ${formKind === "categories" ? "Keamanan Siber" : "jwt-authentication"}`}
                    value={formName}
                    onChange={(e) => {
                      const val = e.target.value;
                      setFormName(val);
                      setFormSlug(slugify(val));
                    }}
                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                  />
                </div>

                <div>
                  <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                    Slug URL <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="text"
                    placeholder="keamanan-siber"
                    value={formSlug}
                    onChange={(e) => setFormSlug(slugify(e.target.value))}
                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                  />
                </div>

                <div>
                  <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                    Deskripsi Ringkas (Opsional)
                  </label>
                  <textarea
                    rows={3}
                    placeholder="Penjelasan ringkas tentang penggunaan istilah ini pada materi dan artikel..."
                    value={formDesc}
                    onChange={(e) => setFormDesc(e.target.value)}
                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                  />
                </div>

                {/* Form Error Banner */}
                <div ref={errorRef}>
                  {formError && (
                    <div
                      id="form-error-alert"
                      role="alert"
                      className="rounded-xl border border-rose-300 bg-rose-50 p-3 font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300"
                    >
                      {formError}
                    </div>
                  )}
                </div>

                <div className="flex items-center justify-end gap-3 pt-2">
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => setCreateModalOpen(false)}
                    className="admin-button-secondary text-xs"
                  >
                    Batal
                  </button>
                  <button
                    type="submit"
                    disabled={busy}
                    className="admin-button text-xs font-bold"
                  >
                    {busy ? "Menyimpan..." : `Simpan ${termConfig[formKind].title}`}
                  </button>
                </div>
              </form>
            </div>
          </div>,
          document.body
        )
      )}

      {/* MODAL 2: KONFIRMASI ARSIP ISTILAH (Portal z-[100]) */}
      {mounted && archiveModalOpen && termToArchive && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setArchiveModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white"
              onClick={(e) => e.stopPropagation()}
            >
              <h3 className="text-base font-extrabold text-rose-600 dark:text-rose-400">
                Arsipkan {termConfig[termToArchive.kind].title}
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin mengarsipkan {termConfig[termToArchive.kind].singular}{" "}
                <span className="font-bold text-slate-900 dark:text-white">
                  &ldquo;{termToArchive.term.name}&rdquo;
                </span>
                ? Hubungan historis pada konten yang sudah menggunakannya tetap dipertahankan, namun istilah ini tidak lagi dapat dipilih untuk konten baru.
              </p>

              <div className="mt-6 flex items-center justify-end gap-3">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setArchiveModalOpen(false)}
                  className="admin-button-secondary text-xs"
                >
                  Batal
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onClick={executeArchive}
                  className="rounded-xl bg-rose-600 px-4 py-2 text-xs font-bold text-white hover:bg-rose-700 transition"
                >
                  {busy ? "Memproses..." : "Ya, Arsipkan"}
                </button>
              </div>
            </div>
          </div>,
          document.body
        )
      )}
    </div>
  );
}
