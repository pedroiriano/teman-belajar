"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import {
  createMicrolearningAction,
  getMicrolearningWorkspaceAction,
  transitionMicrolearningAction,
  updateMicrolearningAction,
  type MicrolearningInput,
  type MicrolearningItem,
  type MicrolearningStatus,
} from "@/app/actions/microlearning";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { CubaSelect2 } from "@/components/cuba-select2";
import MediaPicker from "@/components/media/MediaPicker";

const emptySubscribe = () => () => {};

type Draft = Omit<MicrolearningInput, "expected_version">;

const STORAGE_KEY = "tb_admin_draft_microlearning";

const emptyDraft: Draft = {
  slug: "",
  title: "",
  summary: "",
  body: "",
  format: "quick",
  duration_minutes: 5,
  video_url: "",
  featured_media_id: "",
  related_ids: [],
  seo_title: "",
  seo_description: "",
  indexable: true,
};

const labels: Record<MicrolearningStatus, string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  archived: "Diarsipkan",
};

const microStatusBadgeClasses: Record<string, string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

const formatLabels: Record<string, string> = {
  quick: "Pembelajaran Cepat",
  article: "Artikel Ringkas",
  video: "Video Interaktif",
};

const formatOptions = [
  { value: "quick", label: "Pembelajaran Cepat" },
  { value: "article", label: "Artikel Ringkas" },
  { value: "video", label: "Video" },
];

const statusOptions = [
  { value: "all", label: "Semua Status" },
  { value: "draft", label: "Draf" },
  { value: "in_review", label: "Peninjauan" },
  { value: "approved", label: "Disetujui" },
  { value: "published", label: "Terbit" },
  { value: "archived", label: "Diarsipkan" },
];

const tableHeaders: ColumnHeader[] = [
  { key: "cover", label: "Media", width: "w-16", align: "center" },
  { key: "title", label: "Judul & Topik", sortable: true },
  { key: "format", label: "Format", sortable: true, width: "w-36" },
  { key: "duration", label: "Durasi", sortable: true, align: "center", width: "w-24" },
  { key: "status", label: "Status", sortable: true, align: "center", width: "w-32" },
  { key: "version", label: "Versi", align: "center", width: "w-20" },
  { key: "actions", label: "Aksi", align: "right", width: "w-32" },
];

const slugify = (value: string) =>
  value
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "")
    .slice(0, 160);

const draftFrom = (x: MicrolearningItem): Draft => ({
  slug: x.slug,
  title: x.title,
  summary: x.summary,
  body: x.body,
  format: x.format,
  duration_minutes: x.duration_minutes,
  video_url: x.video_url || "",
  featured_media_id: x.featured_media_id || "",
  related_ids: x.related.map((item) => item.id),
  seo_title: x.seo_title || "",
  seo_description: x.seo_description || "",
  indexable: x.indexable,
});

export default function MicrolearningAdminPage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">("catalog");

  // Data State
  const [items, setItems] = useState<MicrolearningItem[]>([]);
  const [roles, setRoles] = useState<string[]>([]);
  const [selected, setSelected] = useState<MicrolearningItem | null>(null);
  const [draft, setDraft] = useState<Draft>(() => {
    if (typeof window === "undefined") return emptyDraft;
    try {
      const saved = sessionStorage.getItem(STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed && typeof parsed === "object" && parsed.title) {
          return { ...emptyDraft, ...parsed };
        }
      }
    } catch {
      // ignore
    }
    return emptyDraft;
  });
  const [creating, setCreating] = useState(false);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Filter & Pagination State
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("all");
  const [format, setFormat] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [serverTotal, setServerTotal] = useState(0);
  const [sortKey, setSortKey] = useState<string>("title");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("asc");

  // Modal State for Status Transitions
  const [transitionModalOpen, setTransitionModalOpen] = useState(false);
  const [targetTransition, setTargetTransition] = useState<MicrolearningStatus | null>(null);

  // Error Alert & Auto-scroll Reference
  const errorRef = useRef<HTMLDivElement>(null);

  // Permission Checks
  const canWrite = roles.some((role) =>
    ["Super Administrator", "Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Super Administrator", "Portal Administrator", "Reviewer"].includes(role)
  );

  // Load Data from Server Action
  const load = useCallback(async () => {
    setLoading(true);
    const result = await getMicrolearningWorkspaceAction({
      q: query,
      status,
      format, page, pageSize,
    });
    setLoading(false);
    setRoles(result.roles);
    if (!result.success) {
      setError(result.error);
      setItems([]);
      return;
    }
    setItems(result.items);
    setServerTotal(result.pagination?.total ?? result.items.length);
      setPage(current => Math.min(current, Math.max(1, result.pagination?.total_pages ?? 1)));
    setError("");
  }, [query, status, format, page, pageSize]);

  useAdminLiveData(load);

  useEffect(() => {
    let active = true;
    void getMicrolearningWorkspaceAction({ q: query, status, format, page, pageSize }).then(
      (result) => {
        if (!active) return;
        setLoading(false);
        setRoles(result.roles);
        if (!result.success) {
          setError(result.error);
          setItems([]);
          return;
        }
        setItems(result.items);
    setServerTotal(result.pagination?.total ?? result.items.length);
      setPage(current => Math.min(current, Math.max(1, result.pagination?.total_pages ?? 1)));
        setError("");
      }
    );
    return () => {
      active = false;
    };
  }, [query, status, format, page, pageSize]);

  // Session Storage Backup (Autosave)
  useEffect(() => {
    if (!mounted || !creating) return;
    try {
      if (draft.title || draft.body) {
        sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
      }
    } catch {
      // ignore
    }
  }, [mounted, creating, draft]);

  // Scroll lock for transition modal
  useEffect(() => {
    if (!transitionModalOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        setTransitionModalOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [transitionModalOpen, busy]);

  const handleSortChange = (key: string) => {
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("asc");
    }
  };

  const sortedItems = useMemo(() => {
    return [...items].sort((a, b) => {
      let cmp = 0;
      if (sortKey === "title") {
        cmp = a.title.localeCompare(b.title, "id");
      } else if (sortKey === "format") {
        cmp = a.format.localeCompare(b.format);
      } else if (sortKey === "duration") {
        cmp = a.duration_minutes - b.duration_minutes;
      } else if (sortKey === "status") {
        cmp = a.status.localeCompare(b.status);
      }
      return sortDirection === "asc" ? cmp : -cmp;
    });
  }, [items, sortKey, sortDirection]);

  const pagedItems = useMemo(() => {
    return sortedItems;
  }, [sortedItems]);

  // Metrics Calculation
  const metrics = useMemo(() => {
    const total = items.length;
    const published = items.filter((i) => i.status === "published").length;
    const inReview = items.filter((i) => i.status === "in_review").length;
    const draftCount = items.filter((i) => i.status === "draft").length;
    const totalMinutes = items.reduce((sum, i) => sum + (i.duration_minutes || 0), 0);
    return { total, published, inReview, draftCount, totalMinutes };
  }, [items]);

  const set = <K extends keyof Draft>(key: K, value: Draft[K]) =>
    setDraft((current) => ({ ...current, [key]: value }));

  const choose = (item: MicrolearningItem) => {
    setSelected(item);
    setDraft(draftFrom(item));
    setCreating(false);
    setError("");
    setNotice("");
    setActiveTab("workspace");
  };

  const startCreate = () => {
    setSelected(null);
    setDraft(emptyDraft);
    setCreating(true);
    setError("");
    setNotice("");
    setActiveTab("workspace");
  };

  const cancelWorkspace = () => {
    setError("");
    setNotice("");
    setActiveTab("catalog");
  };

  const editable = canWrite && (!selected || selected.status === "draft");

  const relatedOptions = useMemo(
    () =>
      items.filter(
        (item) => item.id !== selected?.id && item.status !== "archived"
      ),
    [items, selected]
  );

  const triggerError = (msg: string) => {
    setError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (!draft.title.trim()) {
      triggerError("Judul materi wajib diisi.");
      return;
    }
    if (!draft.summary.trim()) {
      triggerError("Ringkasan materi wajib diisi.");
      return;
    }
    if (!draft.body.trim()) {
      triggerError("Isi konten materi pembelajaran wajib diisi.");
      return;
    }

    if(draft.title.trim().length<3||draft.summary.trim().length<10||draft.body.trim().length<20){triggerError("Judul minimal 3 karakter, ringkasan 10 karakter, dan isi materi 20 karakter.");return;}
    if(draft.duration_minutes<3||draft.duration_minutes>15){triggerError("Durasi Pembelajaran Singkat harus 3–15 menit.");return;}
    if(draft.related_ids.length>8){triggerError("Pilih maksimal 8 materi terkait.");return;}
    if(draft.format==="video"){try{const url=new URL(draft.video_url);if(url.protocol!=="https:"||url.username||url.password)throw Error();}catch{triggerError("Isi URL video HTTPS yang valid.");return;}}
    setBusy(true);
    setError("");

    const input: MicrolearningInput = {
      ...draft,
      video_url: draft.format === "video" ? draft.video_url : "",
      expected_version: selected?.version,
    };

    const result = selected
      ? await updateMicrolearningAction(selected.id, input)
      : await createMicrolearningAction(input);

    setBusy(false);

    if (!result.success) {
      triggerError(result.error);
      return;
    }

    try {
      sessionStorage.removeItem(STORAGE_KEY);
    } catch {
      // ignore
    }

    setSelected(result.data);
    setDraft(draftFrom(result.data));
    setCreating(false);
    setNotice(
      selected
        ? "Materi pembelajaran berhasil diperbarui."
        : "Draf materi baru berhasil dibuat."
    );
    await load();
  }

  async function handleConfirmTransition() {
    if (!selected || !targetTransition) return;
    if (JSON.stringify(draft) !== JSON.stringify(draftFrom(selected))) {
      setTransitionModalOpen(false);
      triggerError("Simpan perubahan formulir sebelum mengubah status materi.");
      return;
    }
    setBusy(true);
    const result = await transitionMicrolearningAction(selected.id, targetTransition);
    setBusy(false);
    setTransitionModalOpen(false);

    if (!result.success) {
      triggerError(result.error);
      return;
    }

    setSelected(result.data);
    setDraft(draftFrom(result.data));
    setNotice(`Materi berhasil dipindahkan ke status ${labels[targetTransition]}.`);
    await load();
  }

  const actions: Array<{ status: MicrolearningStatus; label: string }> = [];
  if (selected?.status === "draft" && canWrite)
    actions.push({ status: "in_review", label: "Ajukan Peninjauan" });
  if (selected?.status === "in_review" && canReview)
    actions.push(
      { status: "draft", label: "Kembalikan ke Draf" },
      { status: "approved", label: "Setujui" }
    );
  if (selected?.status === "approved" && canReview)
    actions.push(
      { status: "draft", label: "Kembalikan ke Draf" },
      { status: "published", label: "Terbitkan" }
    );
  if (selected?.status === "published" && (canWrite || canReview))
    actions.push({ status: "archived", label: "Arsipkan" });

  const isSessionError =
    error.toLowerCase().includes("sesi") ||
    error.toLowerCase().includes("unauthorized") ||
    error.toLowerCase().includes("token");

  return (
    <div className="admin-page space-y-6" data-cuba-page="microlearning">
      <ContentChangeRequestLink entityType="microlearning" entityId={selected?.id} />
      {/* Top Breadcrumb & Live Context Bar */}
      <header className="admin-page-header">
        <div>
          <p className="admin-kicker">Materi Pembelajaran Mandiri</p>
          <h1 className="admin-page-title">Pembelajaran Singkat</h1>
          <p className="admin-page-copy">
            Kelola modul belajar ringkas 3–15 menit. Dirancang untuk pemahaman kilat dan pemenuhan kompetensi terarah.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <Link
            href="/dashboard/workflow"
            className="admin-button-secondary text-xs"
          >
            Alur Peninjauan
          </Link>
          {canWrite && (
            <button
              type="button"
              className="admin-button flex items-center gap-2 text-xs font-bold"
              onClick={startCreate}
            >
              <AdminIcon name="plus" className="h-4 w-4" />
              Materi Baru
            </button>
          )}
        </div>
      </header>

      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Materi
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {metrics.total}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Tersimpan di katalog
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">
            Terbit (Aktif)
          </p>
          <p className="mt-1 text-2xl font-black text-emerald-600 dark:text-emerald-400">
            {metrics.published}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Dapat diakses publik
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-yellow-600 dark:text-yellow-400 uppercase tracking-wider">
            Peninjauan
          </p>
          <p className="mt-1 text-2xl font-black text-yellow-600 dark:text-yellow-400">
            {metrics.inReview}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Menunggu persetujuan
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wider">
            Draf
          </p>
          <p className="mt-1 text-2xl font-black text-slate-700 dark:text-slate-300">
            {metrics.draftCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Sedang disusun editor
          </p>
        </div>
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Total Waktu Belajar
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400">
            {metrics.totalMinutes} <span className="text-xs font-bold text-slate-500">Mnt</span>
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Akumulasi durasi
          </p>
        </div>
      </div>

      {/* Global Success / Notice Alert */}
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
          Katalog Pembelajaran Singkat
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeTab === "catalog"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {items.length}
          </span>
        </button>

        <button
          type="button"
          onClick={() => {
            if (!selected && !creating) {
              startCreate();
            } else {
              setActiveTab("workspace");
            }
          }}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "workspace"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="file" className="h-4 w-4" />
          {selected ? `Editor: ${selected.title.slice(0, 24)}...` : "Workspace / Form Materi"}
        </button>
      </div>

      {/* TAB 1: KATALOG PEMBELAJARAN SINGKAT (AdminDataTable) */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Daftar Pembelajaran Singkat"
            description="Katalog materi mikro terbit, draf, dan dalam peninjauan."
            itemCount={sortedItems.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul materi, ringkasan, atau slug…"
            statusFilter={status}
            statusOptions={statusOptions}
            onStatusFilterChange={(s) => {
              setStatus(s);
              setPage(1);
            }}
            sortScope="page"
            sortKey={sortKey}
            sortDirection={sortDirection}
            onSortChange={handleSortChange}
            loading={loading}
            emptyState="Tidak ada materi pembelajaran singkat yang sesuai kriteria."
            page={page}
            pageSize={pageSize}
            total={serverTotal}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
            actions={
              <div className="flex items-center gap-2">
                <CubaSelect2
                  value={format}
                  onChange={(val) => {
                    setFormat(val);
                    setPage(1);
                  }}
                  options={[
                    { value: "", label: "Semua Format" },
                    ...formatOptions,
                  ]}
                  placeholder="Filter Format"
                  className="w-48"
                  triggerClassName="!h-9 text-xs"
                />
              </div>
            }
          >
            {pagedItems.map((item) => (
              <tr
                key={item.id}
                className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
              >
                {/* Media Icon */}
                <td className="py-3 px-4 text-center">
                  <div className="mx-auto flex h-9 w-9 items-center justify-center rounded-lg border border-slate-200 bg-slate-100 dark:border-slate-700 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
                    {item.format === "video" ? (
                      <AdminIcon name="media" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                    ) : item.format === "article" ? (
                      <AdminIcon name="file" className="h-4 w-4 text-emerald-600 dark:text-emerald-400" />
                    ) : (
                      <span className="text-xs font-black text-yellow-600 dark:text-yellow-400">⚡</span>
                    )}
                  </div>
                </td>

                {/* Judul & Slug */}
                <td className="py-3 px-4">
                  <button
                    type="button"
                    onClick={() => choose(item)}
                    className="text-left font-bold text-slate-900 group-hover:text-sky-600 dark:text-white dark:group-hover:text-sky-400 transition-colors"
                  >
                    {item.title}
                  </button>
                  <p className="text-[11px] font-mono text-slate-500 dark:text-slate-400 mt-0.5 truncate max-w-md">
                    /{item.slug}
                  </p>
                </td>

                {/* Format */}
                <td className="py-3 px-4 text-xs font-semibold text-slate-600 dark:text-slate-300">
                  {formatLabels[item.format] || item.format}
                </td>

                {/* Durasi */}
                <td className="py-3 px-4 text-center">
                  <span className="inline-flex items-center gap-1 rounded-md bg-slate-100 px-2 py-0.5 text-xs font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
                    {item.duration_minutes} mnt
                  </span>
                </td>

                {/* Status */}
                <td className="py-3 px-4 text-center">
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      microStatusBadgeClasses[item.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {labels[item.status] || item.status}
                  </span>
                </td>

                {/* Versi */}
                <td className="py-3 px-4 text-center text-xs font-mono text-slate-500 dark:text-slate-400">
                  v{item.version}
                </td>

                {/* Aksi */}
                <td className="py-3 px-4 text-right">
                  <div className="flex items-center justify-end gap-1.5">
                    <button
                      type="button"
                      onClick={() => choose(item)}
                      className="admin-button-secondary !py-1 !px-2.5 text-xs font-bold"
                    >
                      Buka
                    </button>
                  </div>
                </td>
              </tr>
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 2: WORKSPACE / FORM EDITOR */}
      {activeTab === "workspace" && (
        <form onSubmit={submit} className="space-y-6">
          {/* Section 1: Informasi Pokok */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  1. Informasi Pokok Materi
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Judul, ringkasan kontekstual, dan tautan permanen (slug).
                </p>
              </div>
              {selected && (
                <div className="flex items-center gap-2">
                  <span className="text-xs text-slate-500">Status:</span>
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      microStatusBadgeClasses[selected.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {labels[selected.status] || selected.status}
                  </span>
                </div>
              )}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Judul Materi <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.title}
                  disabled={!editable}
                  onChange={(e) => {
                    const title = e.target.value;
                    set("title", title);
                    if (creating) {
                      set("slug", slugify(title));
                    }
                  }}
                  placeholder="Contoh: Mengamankan API dengan JWT & Token Refresh"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Slug URL <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.slug}
                  disabled={!editable}
                  onChange={(e) => set("slug", slugify(e.target.value))}
                  placeholder="mengamankan-api-jwt"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Ringkasan Singkat <span className="text-rose-500">*</span>
                </label>
                <textarea
                  rows={2}
                  value={draft.summary}
                  disabled={!editable}
                  onChange={(e) => set("summary", e.target.value)}
                  placeholder="Penjelasan ringkas 1-2 kalimat tentang apa yang akan dipelajari..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Konten Lengkap (Markdown / Teks Pembelajaran) <span className="text-rose-500">*</span>
                </label>
                <textarea
                  rows={8}
                  value={draft.body}
                  disabled={!editable}
                  onChange={(e) => set("body", e.target.value)}
                  placeholder="Tuliskan materi pembelajaran mandiri, panduan langkah, atau catatan penting..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Section 2: Format & Media Pendukung */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                2. Format Materi & Media Pendukung
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Pilih format media pembelajaran, perkiraan waktu baca/tonton, dan cover aset.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Format Materi
                </label>
                <CubaSelect2
                  value={draft.format}
                  disabled={!editable}
                  onChange={(val) => set("format", val as any)}
                  options={formatOptions}
                  placeholder="Pilih format..."
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Estimasi Durasi (Menit)
                </label>
                <input
                  type="number"
                  min={3}
                  max={15}
                  value={draft.duration_minutes}
                  disabled={!editable}
                  onChange={(e) => set("duration_minutes", parseInt(e.target.value, 10) || 3)}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              {draft.format === "video" && (
                <div className="space-y-1 md:col-span-2">
                  <label className="block font-bold text-slate-700 dark:text-slate-300">
                    URL Video HTTPS (YouTube, Vimeo, atau berkas MP4/WebM)
                  </label>
                  <input
                    type="url"
                    value={draft.video_url}
                    disabled={!editable}
                    onChange={(e) => set("video_url", e.target.value)}
                    placeholder="https://www.youtube.com/watch?v=..."
                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                  />
                </div>
              )}

              <div className="space-y-2 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Aset Media Utama / Cover (Opsional)
                </label>
                <div className="flex items-center gap-3">
                  {editable && (
                    <MediaPicker
                      imageOnly
                      buttonLabel="Pilih Media dari Pustaka"
                      onSelect={(m) => set("featured_media_id", m.id)}
                    />
                  )}
                  {draft.featured_media_id && (
                    <div className="flex items-center gap-2 rounded-xl border border-sky-200 bg-sky-50 px-3 py-1.5 text-xs text-sky-800 dark:border-sky-900/60 dark:bg-sky-950/40 dark:text-sky-300 font-mono">
                      <span>ID Media: {draft.featured_media_id}</span>
                      {editable && (
                        <button
                          type="button"
                          onClick={() => set("featured_media_id", "")}
                          className="text-rose-600 hover:text-rose-800 font-bold ml-1"
                        >
                          ✕
                        </button>
                      )}
                    </div>
                  )}
                </div>
              </div>
            </div>
          </div>

          {/* Section 3: Relasi & Materi Terkait */}
          {relatedOptions.length > 0 && (
            <div className="admin-card p-6 space-y-4">
              <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  3. Rekomendasi Materi Terkait
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Tautkan materi lain yang relevan untuk memperdalam pemahaman peserta.
                </p>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3 text-xs">
                {relatedOptions.map((item) => {
                  const isChecked = draft.related_ids.includes(item.id);
                  return (
                    <label
                      key={item.id}
                      className={`flex items-start gap-2.5 rounded-xl border p-3 cursor-pointer transition ${
                        isChecked
                          ? "border-sky-500 bg-sky-50/50 dark:bg-sky-950/30"
                          : "border-slate-200 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-800/40"
                      }`}
                    >
                      <input
                        type="checkbox"
                        checked={isChecked}
                        disabled={!editable}
                        onChange={(e) => {
                          const checked = e.target.checked;
                          set(
                            "related_ids",
                            checked
                              ? [...draft.related_ids, item.id]
                              : draft.related_ids.filter((id) => id !== item.id)
                          );
                        }}
                        className="mt-0.5 rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                      />
                      <div className="min-w-0">
                        <p className="font-bold text-slate-900 dark:text-white truncate">
                          {item.title}
                        </p>
                        <p className="text-[11px] text-slate-500 dark:text-slate-400">
                          {formatLabels[item.format]} · {item.duration_minutes} mnt
                        </p>
                      </div>
                    </label>
                  );
                })}
              </div>
            </div>
          )}

          {/* Section 4: Pengaturan SEO & Indeks */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                4. Pengaturan SEO & Keterlihatan Publik
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Optimasi penelusuran mesin pencari dan keterlihatan di katalog portal.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Judul SEO (Meta Title)
                </label>
                <input
                  type="text"
                  value={draft.seo_title}
                  disabled={!editable}
                  onChange={(e) => set("seo_title", e.target.value)}
                  placeholder={draft.title || "Meta Title untuk mesin pencari"}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Deskripsi SEO (Meta Description)
                </label>
                <input
                  type="text"
                  value={draft.seo_description}
                  disabled={!editable}
                  onChange={(e) => set("seo_description", e.target.value)}
                  placeholder={draft.summary || "Deskripsi singkat di hasil pencarian"}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="md:col-span-2 pt-2">
                <label className="flex items-center gap-2.5 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={draft.indexable}
                    disabled={!editable}
                    onChange={(e) => set("indexable", e.target.checked)}
                    className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                  />
                  <span className="font-bold text-slate-800 dark:text-slate-200 text-xs">
                    Izinkan mesin pencari mengindeks halaman materi ini (index, follow)
                  </span>
                </label>
              </div>
            </div>
          </div>

          {/* Form Error Banner with Auto-scroll */}
          <div ref={errorRef}>
            {error && (
              <div
                id="form-error-alert"
                role="alert"
                className="rounded-xl border border-rose-300 bg-rose-50 p-4 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300 flex items-center justify-between"
              >
                <span>{error}</span>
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
            <div className="flex items-center gap-3">
              <button
                type="button"
                onClick={cancelWorkspace}
                className="admin-button-secondary text-xs"
              >
                Kembali ke Katalog
              </button>

              {selected && actions.length > 0 && (
                <div className="flex items-center gap-1.5 border-l border-slate-200 dark:border-slate-800 pl-3">
                  {actions.map((act) => (
                    <button
                      key={act.status}
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setTargetTransition(act.status);
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700 transition"
                    >
                      {act.label}
                    </button>
                  ))}
                </div>
              )}
            </div>

            <div className="flex items-center gap-3">
              {editable && (
                <button
                  type="submit"
                  disabled={busy}
                  className="admin-button flex items-center gap-2 text-xs font-bold !py-2.5 !px-5"
                >
                  <AdminIcon name="check" className="h-4 w-4" />
                  {busy ? "Menyimpan..." : selected ? "Perbarui Materi" : "Simpan Draf Materi"}
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {/* Modal Dialog for Status Transitions */}
      {mounted && transitionModalOpen && targetTransition && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setTransitionModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white"
              onClick={(e) => e.stopPropagation()}
            >
              <h3 className="text-base font-extrabold">
                Konfirmasi Perubahan Status
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin memindahkan materi pembelajaran{" "}
                <span className="font-bold text-slate-900 dark:text-white">
                  &ldquo;{selected?.title}&rdquo;
                </span>{" "}
                ke status <span className="font-bold text-sky-600 dark:text-sky-400">{labels[targetTransition]}</span>?
              </p>

              <div className="mt-6 flex items-center justify-end gap-3">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setTransitionModalOpen(false)}
                  className="admin-button-secondary text-xs"
                >
                  Batal
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onClick={handleConfirmTransition}
                  className="admin-button text-xs font-bold"
                >
                  {busy ? "Memproses..." : "Ya, Lanjutkan"}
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
