"use client";

import { useMemo, useRef, useState, useEffect, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import type { RecommendationPinItem, CreateRecommendationPinInput } from "@/types/recommendation";
import {
  createAdminRecommendationPinAction,
  deleteAdminRecommendationPinAction,
} from "@/app/actions/recommendations";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { AdminIcon } from "@/components/admin-icon";
import { CubaSelect2 } from "@/components/cuba-select2";
import { useCubaToast } from "@/components/cuba-toast";

const emptySubscribe = () => () => {};

interface CubaRecommendationWorkspaceProps {
  initialPins: RecommendationPinItem[];
}

const targetTypeLabels: Record<string, string> = {
  knowledge: "Basis Pengetahuan",
  microlearning: "Pembelajaran Singkat",
  course: "Kursus Pelatihan",
  learning_path: "Jalur Belajar",
  news: "Berita Penting",
};

const targetTypeBadges: Record<string, string> = {
  knowledge: "cuba-badge-primary",
  microlearning: "cuba-badge-success",
  course: "cuba-badge-primary",
  learning_path: "cuba-badge-primary",
  news: "cuba-badge-neutral",
};

const targetTypeOptions = [
  { value: "knowledge", label: "Basis Pengetahuan (Artikel)" },
  { value: "microlearning", label: "Pembelajaran Singkat (Materi Mikro)" },
  { value: "course", label: "Kursus Pelatihan (LMS Moodle)" },
  { value: "learning_path", label: "Jalur Belajar (Kurikulum)" },
  { value: "news", label: "Berita & Pengumuman Penting" },
];

const tableHeaders: ColumnHeader[] = [
  { key: "title", label: "Konten Rekomendasi & Target", sortable: true },
  { key: "target_type", label: "Tipe Konten", sortable: true, width: "w-44" },
  { key: "weight", label: "Bobot Prioritas", sortable: true, align: "center", width: "w-36" },
  { key: "pinned_by", label: "Kurator / Editor", width: "w-36" },
  { key: "created_at", label: "Waktu Semat", align: "center", width: "w-28" },
  { key: "actions", label: "Aksi", align: "right", width: "w-24" },
];

export function CubaRecommendationWorkspace({ initialPins }: CubaRecommendationWorkspaceProps) {
  const toast = useCubaToast();
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">("catalog");

  const [pins, setPins] = useState<RecommendationPinItem[]>(initialPins);
  const [filter, setFilter] = useState<string>("all");
  const [searchQuery, setSearchQuery] = useState("");
  const [sortKey, setSortKey] = useState<string>("weight");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [formSuccess, setFormSuccess] = useState<string | null>(null);

  // Modal Delete State
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [pinToDelete, setPinToDelete] = useState<RecommendationPinItem | null>(null);

  const [formData, setFormData] = useState<CreateRecommendationPinInput>({
    target_type: "knowledge",
    target_id: "",
    title: "",
    weight: 100,
  });

  const errorRef = useRef<HTMLDivElement>(null);

  // Scroll lock for modal
  useEffect(() => {
    if (!deleteModalOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !isSubmitting) {
        setDeleteModalOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [deleteModalOpen, isSubmitting]);

  const handleSortChange = (key: string) => {
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("desc");
    }
  };

  const filteredAndSorted = useMemo(() => {
    const list = pins.filter((p) => {
      const matchesFilter = filter === "all" || p.target_type === filter;
      const q = searchQuery.toLowerCase().trim();
      const matchesSearch =
        !q ||
        p.title.toLowerCase().includes(q) ||
        p.target_id.toLowerCase().includes(q) ||
        p.pinned_by.toLowerCase().includes(q);
      return matchesFilter && matchesSearch;
    });

    return list.sort((a, b) => {
      let comparison = 0;
      if (sortKey === "title") {
        comparison = (a.title || "").localeCompare(b.title || "", "id");
      } else if (sortKey === "target_type") {
        comparison = (a.target_type || "").localeCompare(b.target_type || "");
      } else if (sortKey === "weight") {
        comparison = (a.weight || 0) - (b.weight || 0);
      } else if (sortKey === "pinned_by") {
        comparison = (a.pinned_by || "").localeCompare(b.pinned_by || "");
      }
      return sortDirection === "asc" ? comparison : -comparison;
    });
  }, [pins, filter, searchQuery, sortKey, sortDirection]);

  const pagedPins = useMemo(() => {
    const start = (page - 1) * pageSize;
    return filteredAndSorted.slice(start, start + pageSize);
  }, [filteredAndSorted, page, pageSize]);

  // Metrics
  const metrics = useMemo(() => {
    const total = pins.length;
    const knowledgeCount = pins.filter((p) => p.target_type === "knowledge").length;
    const microCount = pins.filter((p) => p.target_type === "microlearning").length;
    const courseCount = pins.filter((p) => p.target_type === "course").length;
    const avgWeight = total > 0 ? Math.round(pins.reduce((sum, p) => sum + p.weight, 0) / total) : 0;
    return { total, knowledgeCount, microCount, courseCount, avgWeight };
  }, [pins]);

  const triggerError = (msg: string) => {
    setFormError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  const handleCreatePin = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);
    setFormSuccess(null);

    if (!formData.target_id.trim()) {
      triggerError("ID atau Slug target konten wajib diisi.");
      return;
    }
    if (!formData.title.trim()) {
      triggerError("Judul konten rekomendasi wajib diisi.");
      return;
    }

    setIsSubmitting(true);
    const res = await createAdminRecommendationPinAction(formData);
    setIsSubmitting(false);

    if (!res.success || !res.data) {
      triggerError(res.error || "Gagal menyematkan konten.");
      toast.error("Gagal Menyematkan Konten", res.error || "Terjadi kendala saat menyematkan konten rekomendasi.");
      return;
    }

    setPins([res.data, ...pins]);
    setFormData({
      target_type: "knowledge",
      target_id: "",
      title: "",
      weight: 100,
    });
    setFormSuccess("Konten berhasil disematkan ke kurasi rekomendasi!");
    toast.success("Konten Disematkan", `Konten "${formData.title}" berhasil disematkan ke kurasi rekomendasi.`);
    setActiveTab("catalog");
  };

  const confirmDeletePin = (pin: RecommendationPinItem) => {
    setPinToDelete(pin);
    setDeleteModalOpen(true);
  };

  const executeDeletePin = async () => {
    if (!pinToDelete) return;
    setIsSubmitting(true);
    const res = await deleteAdminRecommendationPinAction(pinToDelete.id);
    setIsSubmitting(false);
    setDeleteModalOpen(false);

    if (res.success) {
      setPins(pins.filter((p) => p.id !== pinToDelete.id));
      setFormSuccess(`Pin rekomendasi "${pinToDelete.title}" berhasil dihapus.`);
      toast.success("Pin Rekomendasi Dihapus", `Konten "${pinToDelete.title}" telah dihapus dari kurasi.`);
    } else {
      triggerError(res.error || "Gagal menghapus pin rekomendasi.");
      toast.error("Gagal Menghapus Pin", res.error || "Terjadi kendala saat menghapus pin rekomendasi.");
    }
    setPinToDelete(null);
  };

  const isSessionError =
    formError &&
    (formError.toLowerCase().includes("sesi") ||
      formError.toLowerCase().includes("unauthorized") ||
      formError.toLowerCase().includes("token"));

  return (
    <div className="space-y-6" data-cuba-component="recommendation-workspace">
      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Disematkan
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {metrics.total}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Konten unggulan kurasi
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Pengetahuan
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400">
            {metrics.knowledgeCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Artikel tersemat
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">
            Microlearning
          </p>
          <p className="mt-1 text-2xl font-black text-emerald-600 dark:text-emerald-400">
            {metrics.microCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Materi kilat tersemat
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-indigo-600 dark:text-indigo-400 uppercase tracking-wider">
            Kursus Pelatihan
          </p>
          <p className="mt-1 text-2xl font-black text-indigo-600 dark:text-indigo-400">
            {metrics.courseCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Program Moodle tersemat
          </p>
        </div>
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wider">
            Bobot Rata-rata
          </p>
          <p className="mt-1 text-2xl font-black text-slate-800 dark:text-slate-200 font-mono">
            {metrics.avgWeight}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Skor prioritas feed
          </p>
        </div>
      </div>

      {/* Global Success / Notice */}
      {formSuccess && (
        <div
          role="status"
          className="rounded-xl border border-sky-300 bg-sky-50 p-4 text-sm font-bold text-sky-900 dark:border-sky-800 dark:bg-sky-950/40 dark:text-sky-300 flex items-center justify-between"
        >
          <span>{formSuccess}</span>
          <button
            type="button"
            onClick={() => setFormSuccess(null)}
            className="text-xs text-sky-700 hover:text-sky-900 font-bold ml-4"
          >
            Tutup
          </button>
        </div>
      )}

      {/* Tab Navigation Controls */}
      <div className="flex items-center gap-2 border-b border-slate-200 dark:border-slate-800 pb-2">
        <button
          type="button"
          onClick={() => setActiveTab("catalog")}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "catalog"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="list" className="h-4 w-4" />
          Daftar Rekomendasi Disematkan
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeTab === "catalog"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {pins.length}
          </span>
        </button>

        <button
          type="button"
          onClick={() => setActiveTab("workspace")}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "workspace"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="plus" className="h-4 w-4" />
          Sematkan Konten Baru
        </button>
      </div>

      {/* TAB 1: KATALOG REKOMENDASI TERSEMAT (AdminDataTable) */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Daftar Konten Tersemat (*Editorial Pinning*)"
            description="Konten dengan prioritas bobot tinggi pada feed beranda portal pembelajar."
            itemCount={filteredAndSorted.length}
            headers={tableHeaders}
            searchQuery={searchQuery}
            onSearchChange={(q) => {
              setSearchQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul, ID target, atau kurator..."
            sortKey={sortKey}
            sortDirection={sortDirection}
            onSortChange={handleSortChange}
            emptyState="Tidak ada konten rekomendasi yang sesuai filter pencarian."
            page={page}
            pageSize={pageSize}
            total={filteredAndSorted.length}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
            actions={
              <div className="flex items-center gap-2">
                <CubaSelect2
                  value={filter}
                  onChange={(val) => {
                    setFilter(val);
                    setPage(1);
                  }}
                  options={[
                    { value: "all", label: "Semua Tipe Konten" },
                    ...targetTypeOptions,
                  ]}
                  placeholder="Filter Tipe Konten"
                  className="w-56"
                  triggerClassName="!h-9 text-xs"
                />
              </div>
            }
          >
            {pagedPins.map((pin) => (
              <tr
                key={pin.id}
                className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
              >
                {/* Judul & Target */}
                <td className="py-3 px-4">
                  <div className="font-bold text-slate-900 dark:text-white">
                    {pin.title}
                  </div>
                  <div className="font-mono text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1.5">
                    <span className="text-sky-600 dark:text-sky-400 font-semibold">Target ID:</span>
                    <span>{pin.target_id}</span>
                  </div>
                </td>

                {/* Tipe Konten */}
                <td className="py-3 px-4 text-xs">
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      targetTypeBadges[pin.target_type] || "cuba-badge-neutral"
                    }`}
                  >
                    {targetTypeLabels[pin.target_type] || pin.target_type}
                  </span>
                </td>

                {/* Bobot */}
                <td className="py-3 px-4 text-center">
                  <div className="inline-flex items-center gap-1.5 rounded-lg border border-sky-200 bg-sky-50 px-2.5 py-1 text-xs font-bold text-sky-800 dark:border-sky-900/60 dark:bg-sky-950/40 dark:text-sky-300">
                    <span className="font-mono font-black">{pin.weight}</span>
                    <span className="text-[10px] font-normal text-sky-600 dark:text-sky-400">skor</span>
                  </div>
                </td>

                {/* Kurator */}
                <td className="py-3 px-4 text-xs text-slate-600 dark:text-slate-300">
                  {pin.pinned_by}
                </td>

                {/* Waktu Semat */}
                <td className="py-3 px-4 text-center text-xs font-mono text-slate-500 dark:text-slate-400">
                  {pin.created_at ? new Date(pin.created_at).toLocaleDateString("id-ID") : "-"}
                </td>

                {/* Aksi */}
                <td className="py-3 px-4 text-right">
                  <button
                    type="button"
                    onClick={() => confirmDeletePin(pin)}
                    className="rounded-lg p-1.5 text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition"
                    title="Lepas Sematan"
                  >
                    <AdminIcon name="trash" className="h-4 w-4" />
                  </button>
                </td>
              </tr>
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 2: WORKSPACE / FORM SEMATKAN KONTEN BARU */}
      {activeTab === "workspace" && (
        <form onSubmit={handleCreatePin} className="space-y-6">
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                1. Informasi Konten yang Disematkan
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Pilih modul asal, masukkan identifier slug/ID, dan tulis judul konten yang representatif.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Tipe Modul Konten <span className="text-rose-500">*</span>
                </label>
                <CubaSelect2
                  value={formData.target_type}
                  onChange={(val) => setFormData({ ...formData, target_type: val as any })}
                  options={targetTypeOptions}
                  placeholder="Pilih modul..."
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  ID / Slug Target Konten <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  placeholder="Contoh: art-security-intro atau slug-kursus"
                  value={formData.target_id}
                  onChange={(e) => setFormData({ ...formData, target_id: e.target.value })}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Judul Konten Rekomendasi <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  placeholder="Contoh: Pengantar Praktis Keamanan Siber di Lingkungan Kerja"
                  value={formData.title}
                  onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Section 2: Bobot & Prioritas Algoritma Feed */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                2. Pembobotan Prioritas (*Feed Ranking Weight*)
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Nilai bobot mempengaruhi posisi urutan konten pada feed rekomendasi beranda pengguna.
              </p>
            </div>

            <div className="space-y-4 text-xs max-w-xl">
              <div>
                <div className="flex justify-between items-center mb-2">
                  <label className="font-bold text-slate-700 dark:text-slate-300">
                    Bobot Rekomendasi (50 – 500)
                  </label>
                  <span className="inline-flex items-center gap-1 rounded-lg bg-sky-100 px-3 py-1 font-mono font-black text-sm text-sky-800 dark:bg-sky-950/80 dark:text-sky-300 border border-sky-200 dark:border-sky-800">
                    {formData.weight} <span className="text-[11px] font-normal">poin</span>
                  </span>
                </div>
                <input
                  type="range"
                  min="50"
                  max="500"
                  step="10"
                  value={formData.weight}
                  onChange={(e) => setFormData({ ...formData, weight: Number(e.target.value) })}
                  className="w-full accent-sky-600 h-2 bg-slate-200 rounded-lg cursor-pointer dark:bg-slate-700"
                />
                <div className="flex justify-between text-[11px] text-slate-400 mt-1 font-mono">
                  <span>50 (Standar)</span>
                  <span>250 (Prioritas Tinggi)</span>
                  <span>500 (Sorotan Teratas)</span>
                </div>
              </div>
            </div>
          </div>

          {/* Form Error Banner with Auto-scroll */}
          <div ref={errorRef}>
            {formError && (
              <div
                id="form-error-alert"
                role="alert"
                className="rounded-xl border border-rose-300 bg-rose-50 p-4 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 flex items-center justify-between"
              >
                <span>{formError}</span>
                {isSessionError && (
                  <button
                    type="button"
                    onClick={() => window.location.reload()}
                    className="rounded-lg bg-rose-600 px-3 py-1 text-white hover:bg-rose-700 font-bold text-xs shadow-sm ml-4 shrink-0"
                  >
                    Muat Ulang Halaman & Masuk Ulang
                  </button>
                )}
              </div>
            )}
          </div>

          {/* Form Footer Actions Bar */}
          <div className="admin-card p-4 flex flex-col sm:flex-row items-center justify-between gap-4 sticky bottom-4 z-10 shadow-lg border-sky-100 dark:border-sky-950/60">
            <div>
              <button
                type="button"
                onClick={() => setActiveTab("catalog")}
                className="admin-button-secondary text-xs"
              >
                Kembali ke Katalog
              </button>
            </div>

            <div className="flex items-center gap-3">
              <button
                type="submit"
                disabled={isSubmitting}
                className="admin-button flex items-center gap-2 text-xs font-bold !py-2.5 !px-5"
              >
                <AdminIcon name="check" className="h-4 w-4" />
                {isSubmitting ? "Menyematkan..." : "Sematkan Konten"}
              </button>
            </div>
          </div>
        </form>
      )}

      {/* MODAL KONFIRMASI HAPUS PIN (Portal z-[100]) */}
      {mounted && deleteModalOpen && pinToDelete && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!isSubmitting) setDeleteModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white"
              onClick={(e) => e.stopPropagation()}
            >
              <h3 className="text-base font-extrabold">
                Lepaskan Sematan Rekomendasi
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin melepas sematan rekomendasi untuk konten{" "}
                <span className="font-bold text-slate-900 dark:text-white">
                  &ldquo;{pinToDelete.title}&rdquo;
                </span>
                ? Konten ini tidak akan lagi mendapatkan prioritas bobot kurasi di beranda publik.
              </p>

              <div className="mt-6 flex items-center justify-end gap-3">
                <button
                  type="button"
                  disabled={isSubmitting}
                  onClick={() => setDeleteModalOpen(false)}
                  className="admin-button-secondary text-xs"
                >
                  Batal
                </button>
                <button
                  type="button"
                  disabled={isSubmitting}
                  onClick={executeDeletePin}
                  className="rounded-xl bg-rose-600 px-4 py-2 text-xs font-bold text-white hover:bg-rose-700 transition"
                >
                  {isSubmitting ? "Menghapus..." : "Ya, Lepas Sematan"}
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
