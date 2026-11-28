"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { CubaSelect2 } from "@/components/cuba-select2";
import {
  getCourseReviewsAction,
  moderateReviewStatusAction,
  type CourseReview,
} from "@/app/actions/course-reviews";
import { getTrainingWorkspaceAction, type TrainingProgram } from "@/app/actions/training-programs";

const statusBadges: Record<string, { label: string; className: string }> = {
  published: { label: "Terbit", className: "cuba-badge-success" },
  flagged: { label: "Ditandai", className: "cuba-badge-warning" },
  hidden: { label: "Disembunyikan", className: "cuba-badge-neutral" },
};

const tableHeaders: ColumnHeader[] = [
  { key: "author_name", label: "Pembelajar", sortable: true },
  { key: "program_slug", label: "Program Pelatihan", sortable: true },
  { key: "rating", label: "Rating", sortable: true, align: "center" },
  { key: "content", label: "Ulasan & Komentar" },
  { key: "created_at", label: "Tanggal", sortable: true },
  { key: "status", label: "Status", sortable: true, align: "center" },
  { label: "Aksi Moderasi", align: "right" },
];

export default function CourseReviewsAdminPage() {
  const [reviews, setReviews] = useState<CourseReview[]>([]);
  const [programs, setPrograms] = useState<TrainingProgram[]>([]);
  const [loading, setLoading] = useState(true);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const [total, setTotal] = useState(0);
  const [portalUrl, setPortalUrl] = useState("");
  const [roles, setRoles] = useState<string[]>([]);
  const [sortKey, setSortKey] = useState("created_at");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const canModerate = roles.some(role => ["Portal Administrator", "Content Editor", "Reviewer"].includes(role));

  // Filter states
  const [programFilter, setProgramFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("all");
  const [ratingFilter, setRatingFilter] = useState<number | "all">("all");
  const [searchQuery, setSearchQuery] = useState("");

  const filter = useMemo(() => ({
    program_slug: programFilter === "all" ? undefined : programFilter,
    status: statusFilter, rating: ratingFilter === "all" ? undefined : ratingFilter,
    q: searchQuery, page, page_size: pageSize, sort: sortKey, direction: sortDirection,
  }), [programFilter, statusFilter, ratingFilter, searchQuery, page, pageSize, sortKey, sortDirection]);
  const [refreshVersion, setRefreshVersion] = useState(0);
  const refreshData = useCallback(() => setRefreshVersion(value => value + 1), []);
  useEffect(() => {
    let active = true;
    const timer = setTimeout(() => {
      setLoading(true); setError("");
      void getCourseReviewsAction(filter).then(result => {
        if (!active) return;
        setLoading(false); setRoles(result.roles);
        if (!result.success) { setError(result.error || "Gagal memuat ulasan."); setReviews([]); setTotal(0); return; }
        setReviews(result.reviews); setTotal(result.pagination.total); setPortalUrl(result.portalUrl);
        const lastPage = Math.max(1, result.pagination.total_pages);
        if (page > lastPage) setPage(lastPage);
      }).catch(() => { if (active) { setLoading(false); setError("Gagal memuat ulasan. Coba perbarui data."); } });
    }, 250);
    return () => { active = false; clearTimeout(timer); };
  }, [filter, page, refreshVersion]);
  useEffect(() => {
    let active = true;
    void getTrainingWorkspaceAction().then(result => { if (active && result.success) setPrograms(result.programs); });
    return () => { active = false; };
  }, []);
  useEffect(() => {
    const refresh = () => { if (document.visibilityState === "visible") refreshData(); };
    window.addEventListener("focus", refresh);
    const timer = window.setInterval(refresh, 30000);
    return () => { window.removeEventListener("focus", refresh); window.clearInterval(timer); };
  }, [refreshData]);

  async function handleModerate(id: string, status: "published" | "hidden" | "flagged") {
    setBusyId(id);
    setError("");
    setNotice("");
    const res = await moderateReviewStatusAction(id, status);
    if (!res.success) {
      setError(res.error || "Gagal memoderasi ulasan.");
    } else {
      const label = statusBadges[status]?.label || status;
      setNotice(`Status ulasan berhasil diubah menjadi: ${label}.`);
      refreshData();
    }
    setBusyId(null);
  }

  // Summary metrics
  const stats = useMemo(() => {
    const total = reviews.length;
    const published = reviews.filter((r) => r.status === "published").length;
    const flagged = reviews.filter((r) => r.status === "flagged").length;
    const hidden = reviews.filter((r) => r.status === "hidden").length;
    const avg =
      total > 0
        ? (reviews.reduce((acc, r) => acc + r.rating, 0) / total).toFixed(1)
        : "0.0";
    return { total, published, flagged, hidden, avg };
  }, [reviews]);

  const handleSortChange = (key: string) => {
    setPage(1);
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("desc");
    }
  };


  return (
    <div className="admin-page space-y-6" data-cuba-page="course-reviews">
      {/* Page Header */}
      <div className="admin-page-header">
        <div>
          <p className="admin-kicker">Ruang Kerja Editorial</p>
          <h1 className="admin-page-title">Moderasi Ulasan Pelatihan</h1>
          <p className="admin-page-copy">
            Kelola ulasan dan rating pembelajar untuk seluruh program pelatihan. Jaga mutu feedback, transparansi komunitas, dan moderasi konten sensitif.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <Link
            href="/dashboard/training-programs"
            className="admin-button-secondary text-xs"
          >
            Katalog Program
          </Link>
          <button
            type="button"
            onClick={refreshData}
            disabled={loading}
            className="admin-button text-xs"
          >
            {loading ? "Menyegarkan..." : "Segarkan Data"}
          </button>
        </div>
      </div>

      {/* Notifications */}
      {notice ? (
        <div className="p-3.5 rounded-xl border border-emerald-200 bg-emerald-50 dark:bg-emerald-950/40 text-emerald-800 dark:text-emerald-200 text-xs font-semibold flex items-center justify-between">
          <span>{notice}</span>
          <button
            type="button"
            onClick={() => setNotice("")}
            className="text-emerald-600 hover:text-emerald-900 dark:hover:text-white"
          >
            ✕
          </button>
        </div>
      ) : null}

      {error ? (
        <div className="p-3.5 rounded-xl border border-rose-200 bg-rose-50 dark:bg-rose-950/40 text-rose-800 dark:text-rose-200 text-xs font-semibold flex items-center justify-between">
          <span>{error}</span>
          <button
            type="button"
            onClick={() => setError("")}
            className="text-rose-600 hover:text-rose-900 dark:hover:text-white"
          >
            ✕
          </button>
        </div>
      ) : null}

      {/* Cuba Metrics Grid */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="admin-card p-4 space-y-1">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider">Total Ulasan</p>
          <div className="text-2xl font-black text-slate-900 dark:text-white">{loading ? "…" : total}</div>
          <p className="text-[11px] text-slate-400">Jumlah sesuai filter server</p>
        </div>
        <div className="admin-card p-4 space-y-1">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider">Rating Rata-rata</p>
          <div className="text-2xl font-black text-sky-600 dark:text-sky-400 flex items-center gap-1">
            <span>★</span>
            <span>{stats.avg}</span>
          </div>
          <p className="text-[11px] text-slate-400">Rata-rata pada halaman ini</p>
        </div>
        <div className="admin-card p-4 space-y-1">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider">Perlu Peninjauan</p>
          <div className="text-2xl font-black text-yellow-600 dark:text-yellow-400">{stats.flagged}</div>
          <p className="text-[11px] text-slate-400">Ditandai pada halaman ini</p>
        </div>
        <div className="admin-card p-4 space-y-1">
          <p className="text-xs font-bold text-slate-500 uppercase tracking-wider">Terbit pada Halaman Ini</p>
          <div className="text-2xl font-black text-emerald-600 dark:text-emerald-400">{stats.published}</div>
          <p className="text-[11px] text-slate-400">{stats.hidden} disembunyikan pada halaman ini</p>
        </div>
      </div>

      {/* AdminDataTable Component */}
      <AdminDataTable
        title="Daftar Ulasan & Rating"
        description="Kelola dan moderasi feedback pembelajar seluruh program pelatihan secara terpadu."
        itemCount={total}
        headers={tableHeaders}
        loading={loading}
        emptyState="Belum ada ulasan yang sesuai dengan filter atau kata kunci."
        sortKey={sortKey}
        sortDirection={sortDirection}
        onSortChange={handleSortChange}
        sortScope="dataset"
        searchScope="dataset"
        searchQuery={searchQuery}
        onSearchChange={(q) => {
          setSearchQuery(q);
          setPage(1);
        }}
        searchPlaceholder="Cari pembelajar, program, atau isi ulasan…"
        statusFilter={statusFilter}
        statusOptions={[
          { value: "all", label: "Semua Status" },
          { value: "published", label: "Terbit (Aktif)" },
          { value: "flagged", label: "Ditandai (Perlu Ditinjau)" },
          { value: "hidden", label: "Disembunyikan" },
        ]}
        onStatusFilterChange={(s) => {
          setStatusFilter(s);
          setPage(1);
        }}
        page={page}
        pageSize={pageSize}
        total={total}
        onPageChange={setPage}
        onPageSizeChange={(sz) => {
          setPageSize(sz);
          setPage(1);
        }}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <div className="w-56">
              <CubaSelect2
                id="review-program-filter"
                value={programFilter}
                onChange={(val) => {
                  setProgramFilter(val);
                  setPage(1);
                }}
                options={[
                  { value: "all", label: "Semua Program" },
                  ...programs.map((p) => ({
                    value: p.slug,
                    label: p.title,
                  })),
                ]}
                placeholder="Filter Program"
                clearable={false}
              />
            </div>
            <div className="w-44">
              <CubaSelect2
                id="review-rating-filter"
                value={String(ratingFilter)}
                onChange={(val) => {
                  setRatingFilter(val === "all" ? "all" : Number(val));
                  setPage(1);
                }}
                options={[
                  { value: "all", label: "Semua Rating (1-5)" },
                  { value: "5", label: "5 Bintang (★★★★★)" },
                  { value: "4", label: "4 Bintang (★★★★☆)" },
                  { value: "3", label: "3 Bintang (★★★☆☆)" },
                  { value: "2", label: "2 Bintang (★★☆☆☆)" },
                  { value: "1", label: "1 Bintang (★☆☆☆☆)" },
                ]}
                placeholder="Filter Rating"
                clearable={false}
              />
            </div>
          </div>
        }
      >
        {reviews.map((item) => {
          const badge = statusBadges[item.status] || {
            label: item.status,
            className: "cuba-badge-neutral",
          };
          const isBusy = busyId === item.id;
          const formattedDate = new Date(item.created_at).toLocaleDateString("id-ID", {
            day: "numeric",
            month: "short",
            year: "numeric",
          });

          return (
            <tr key={item.id} className="hover:bg-slate-50/50 dark:hover:bg-slate-800/40 transition">
              <td className="py-3.5 px-4 font-bold text-slate-900 dark:text-white whitespace-nowrap">
                {item.author_name}
              </td>
              <td className="py-3.5 px-4 font-medium text-slate-600 dark:text-slate-300">
                {portalUrl ? <Link
                  href={`${portalUrl}/training-programs/${encodeURIComponent(item.program_slug)}`}
                  target="_blank" rel="noopener noreferrer"
                  className="hover:underline hover:text-sky-600 dark:hover:text-sky-400 font-mono text-xs"
                >
                  {item.program_slug}
                </Link> : <span>{item.program_slug}</span>}
              </td>
              <td className="py-3.5 px-4 text-center whitespace-nowrap">
                <span className="font-black text-yellow-500 text-xs">
                  {item.rating} ★
                </span>
              </td>
              <td className="py-3.5 px-4 max-w-sm">
                {item.title ? (
                  <div className="font-bold text-slate-800 dark:text-slate-200 truncate">
                    {item.title}
                  </div>
                ) : null}
                <div className="text-slate-500 dark:text-slate-400 line-clamp-2 text-[11px] leading-relaxed">
                  {item.content}
                </div>
              </td>
              <td className="py-3.5 px-4 text-slate-400 whitespace-nowrap text-[11px]">
                {formattedDate}
              </td>
              <td className="py-3.5 px-4 text-center whitespace-nowrap">
                <span className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold ${badge.className}`}>
                  {badge.label}
                </span>
              </td>
              <td className="py-3.5 px-4 text-end whitespace-nowrap">
                <div className="inline-flex items-center gap-1.5">
                  {item.status !== "published" ? (
                    <button
                      type="button"
                      onClick={() => handleModerate(item.id, "published")}
                      disabled={isBusy || !canModerate || loading}
                      className="px-2.5 py-1 text-[11px] font-semibold rounded-lg bg-emerald-50 text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-950/40 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800 transition disabled:opacity-50"
                    >
                      Terbitkan
                    </button>
                  ) : null}
                  {item.status !== "flagged" ? (
                    <button
                      type="button"
                      onClick={() => handleModerate(item.id, "flagged")}
                      disabled={isBusy || !canModerate || loading}
                      className="px-2.5 py-1 text-[11px] font-semibold rounded-lg bg-yellow-50 text-yellow-700 hover:bg-yellow-100 dark:bg-yellow-950/40 dark:text-yellow-300 border border-yellow-200 dark:border-yellow-800 transition disabled:opacity-50"
                    >
                      Tandai
                    </button>
                  ) : null}
                  {item.status !== "hidden" ? (
                    <button
                      type="button"
                      onClick={() => handleModerate(item.id, "hidden")}
                      disabled={isBusy || !canModerate || loading}
                      className="px-2.5 py-1 text-[11px] font-semibold rounded-lg bg-slate-100 text-slate-700 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 border border-slate-300 dark:border-slate-700 transition disabled:opacity-50"
                    >
                      Sembunyikan
                    </button>
                  ) : null}
                </div>
              </td>
            </tr>
          );
        })}
      </AdminDataTable>
    </div>
  );
}
