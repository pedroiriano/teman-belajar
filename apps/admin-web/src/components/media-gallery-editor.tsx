"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import MediaPicker from "@/components/media/MediaPicker";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { CubaSelect2 } from "@/components/cuba-select2";
import { useCubaToast } from "@/components/cuba-toast";
import { MediaPreviewImage } from "@/components/media/MediaPreviewImage";
import type { MediaSelection } from "@/components/media/types";

const emptySubscribe = () => () => {};

type Kind = "image_gallery" | "video_hub";
type Status = "draft" | "in_review" | "approved" | "published" | "archived";

const STORAGE_KEY = "tb_admin_draft_media_gallery";

type GalleryItem = {
  id?: string;
  media_id: string;
  sort_order: number;
  featured: boolean;
  caption?: string;
  alt_text?: string;
  decorative: boolean;
  transcript?: string;
  mime_type?: string;
  display_filename?: string;
};

type Collection = {
  id: string;
  slug: string;
  title: string;
  summary: string;
  kind: Kind;
  status: Status;
  featured: boolean;
  seo_title?: string;
  seo_description?: string;
  indexable: boolean;
  version: number;
  items: GalleryItem[];
};

type Draft = Omit<Collection, "id" | "status" | "version">;

const empty: Draft = {
  slug: "",
  title: "",
  summary: "",
  kind: "image_gallery",
  featured: false,
  indexable: true,
  items: [],
};

const labels: Record<Status, string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  archived: "Diarsipkan",
};

const statusBadgeClasses: Record<Status, string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

const kindLabels: Record<Kind, string> = {
  image_gallery: "Galeri Foto",
  video_hub: "Video Hub",
};

const kindOptions = [
  { value: "image_gallery", label: "Galeri Foto (Album Gambar)" },
  { value: "video_hub", label: "Video Hub (Repositori Video)" },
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
  { key: "cover", label: "Cover / Jenis", width: "w-32", align: "center" },
  { key: "title", label: "Judul Koleksi & Slug", sortable: true },
  { key: "items_count", label: "Jumlah Aset", align: "center", width: "w-28", sortable: true },
  { key: "featured", label: "Sorotan", align: "center", width: "w-24" },
  { key: "status", label: "Status", align: "center", width: "w-32", sortable: true },
  { key: "version", label: "Versi", align: "center", width: "w-20" },
  { key: "actions", label: "Aksi", align: "right", width: "w-28" },
];

const slugify = (value: string) =>
  value
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "")
    .slice(0, 160);

const fromCollection = (item: Collection): Draft => ({
  slug: item.slug,
  title: item.title,
  summary: item.summary,
  kind: item.kind,
  featured: item.featured,
  seo_title: item.seo_title || "",
  seo_description: item.seo_description || "",
  indexable: item.indexable,
  items: item.items.map((media) => ({
    ...media,
    caption: media.caption || "",
    alt_text: media.alt_text || "",
    transcript: media.transcript || "",
  })),
});

const toInput= (draft: Draft) => ({
  slug: draft.slug,
  title: draft.title,
  summary: draft.summary,
  kind: draft.kind,
  featured: draft.featured,
  seo_title: draft.seo_title,
  seo_description: draft.seo_description,
  indexable: draft.indexable,
  items: draft.items.map((item) => ({
    media_id: item.media_id,
    sort_order: item.sort_order,
    featured: item.featured,
    caption: item.caption,
    alt_text: item.alt_text,
    decorative: item.decorative,
    transcript: item.transcript,
  })),
});

const responseError = (status: number) =>
  status === 401
    ? "Sesi Admin berakhir. Silakan masuk kembali."
    : status === 403
    ? "Anda tidak memiliki izin untuk tindakan ini."
    : status === 409
    ? "Koleksi berubah di server. Muat ulang sebelum menyimpan."
    : status === 422
    ? "Periksa kembali metadata, aset, urutan, dan tahap koleksi."
    : "Layanan galeri media sementara tidak tersedia.";

export default function MediaGalleryEditor({ roles }: { roles: string[] }) {
  const toast = useCubaToast();
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">("catalog");

  const [items, setItems] = useState<Collection[]>([]);
  const [selected, setSelected] = useState<Collection | null>(null);
  const [draft, setDraft] = useState<Draft>(() => {
    if (typeof window === "undefined") return empty;
    try {
      const saved = sessionStorage.getItem(STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed && typeof parsed === "object" && parsed.title) {
          return { ...empty, ...parsed };
        }
      }
    } catch {
      // ignore
    }
    return empty;
  });
  const [creating, setCreating] = useState(false);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Filters & Pagination
  const [query, setQuery] = useState("");
  const [kindFilter, setKindFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [serverTotal, setServerTotal] = useState(0);
  const loadAbort = useRef<AbortController | null>(null);
  const [sortKey, setSortKey] = useState("title");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("asc");

  // Transition Modal State
  const [transitionModalOpen, setTransitionModalOpen] = useState(false);
  const [targetTransition, setTargetTransition] = useState<Status | null>(null);

  const errorRef = useRef<HTMLDivElement>(null);

  const canWrite = roles.some((role) =>
    ["Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Portal Administrator", "Reviewer"].includes(role)
  );

  const load = useCallback(async () => {
    loadAbort.current?.abort();
    const controller = new AbortController();
    loadAbort.current = controller;
    setLoading(true);
    try {
      const params = new URLSearchParams({page: String(page), page_size: String(pageSize), q: query, kind: kindFilter, status: statusFilter});
      const response = await fetch(`/api/bff/media-collections?${params}`, {
        cache: "no-store",
        signal: controller.signal,
      });
      const payload = await response.json();
      if (!response.ok) throw new Error(responseError(response.status));
      if (controller.signal.aborted) return;
      setItems(payload.data || []);
      setServerTotal(payload.total ?? 0);
      if (page > Math.max(1, payload.total_pages || 1)) setPage(Math.max(1, payload.total_pages || 1));
      setError("");
    } catch (caught) {
      if (controller.signal.aborted) return;
      setItems([]);
      setError(caught instanceof Error ? caught.message : "Galeri belum dapat dimuat");
    } finally {
      if (!controller.signal.aborted) setLoading(false);
    }
  }, [page, pageSize, query, kindFilter, statusFilter]);

  useAdminLiveData(load);

  useEffect(() => {
    const timer = window.setTimeout(() => void load(), 0);
    return () => { window.clearTimeout(timer); loadAbort.current?.abort(); };
  }, [load]);

  // Session Storage Backup (Autosave)
  useEffect(() => {
    if (!mounted || !creating) return;
    try {
      if (draft.title || draft.items.length > 0) {
        sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
      }
    } catch {
      // ignore
    }
  }, [mounted, creating, draft]);

  // Scroll lock for modal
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

  // Metrics
  const metrics = useMemo(() => {
    const total = items.length;
    const imageCount = items.filter((i) => i.kind === "image_gallery").length;
    const videoCount = items.filter((i) => i.kind === "video_hub").length;
    const published = items.filter((i) => i.status === "published").length;
    const draftCount = items.filter((i) => i.status === "draft").length;
    return { total, imageCount, videoCount, published, draftCount };
  }, [items]);

  const set = <K extends keyof Draft>(key: K, value: Draft[K]) =>
    setDraft((current) => ({ ...current, [key]: value }));

  const choose = (item: Collection) => {
    setSelected(item);
    setDraft(fromCollection(item));
    setCreating(false);
    setError("");
    setNotice("");
    setActiveTab("workspace");
  };

  const startCreate = () => {
    setSelected(null);
    setDraft(empty);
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

  const addMedia = (media: MediaSelection) => {
    if (draft.items.some((item) => item.media_id === media.id)) {
      triggerError("Aset media ini sudah ada dalam koleksi.");
      return;
    }
    set("items", [
      ...draft.items,
      {
        media_id: media.id,
        sort_order: draft.items.length,
        featured: draft.items.length === 0,
        caption: "",
        alt_text: draft.kind === "image_gallery" ? media.insertion_alt_text || media.alt_text || "" : "",
        decorative: draft.kind === "image_gallery" && media.decorative,
        transcript: "",
        mime_type: media.detected_mime_type,
        display_filename: media.display_filename || media.original_filename || "Media",
      },
    ]);
  };

  const updateItem = (index: number, patch: Partial<GalleryItem>) =>
    set("items", draft.items.map((item, i) => (i === index ? { ...item, ...patch } : item)));

  const removeItem = (index: number) => {
    const nextItems = draft.items
      .filter((_, i) => i !== index)
      .map((item, i) => ({ ...item, sort_order: i }));
    if (nextItems.length > 0 && !nextItems.some((item) => item.featured)) {
      nextItems[0] = { ...nextItems[0], featured: true };
    }
    set("items", nextItems);
  };

  const move = (index: number, direction: -1 | 1) => {
    const next = index + direction;
    if (next < 0 || next >= draft.items.length) return;
    const copy = [...draft.items];
    [copy[index], copy[next]] = [copy[next], copy[index]];
    set("items", copy.map((item, i) => ({ ...item, sort_order: i })));
  };

  const feature = (index: number) =>
    set("items", draft.items.map((item, i) => ({ ...item, featured: i === index })));

  const triggerError = (msg: string) => {
    setError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  async function save(event: React.FormEvent) {
    event.preventDefault();
    if (!draft.title.trim()) {
      triggerError("Judul koleksi media wajib diisi.");
      return;
    }
    if (!draft.summary.trim()) {
      triggerError("Ringkasan deskripsi koleksi wajib diisi.");
      return;
    }
    if (draft.items.length === 0) {
      triggerError("Koleksi minimal harus memiliki 1 aset media.");
      return;
    }

    setBusy(true);
    setError("");
    try {
      const input = toInput(draft);
      const response = await fetch(
        selected ? `/api/bff/media-collections/${selected.id}` : "/api/bff/media-collections",
        {
          method: selected ? "PATCH" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(
            selected ? { expected_version: selected.version, collection:input } : input
          ),
        }
      );
      const payload = await response.json();
      if (!response.ok) throw new Error(responseError(response.status));

      try {
        sessionStorage.removeItem(STORAGE_KEY);
      } catch {
        // ignore
      }

      setSelected(payload.data);
      setDraft(fromCollection(payload.data));
      setCreating(false);
      const msg = selected ? "Koleksi galeri berhasil diperbarui." : "Draf koleksi galeri berhasil dibuat.";
      setNotice(msg);
      toast.success(selected ? "Galeri Diperbarui" : "Draf Galeri Dibuat", msg);
      await load();
    } catch (caught) {
      const errMsg = caught instanceof Error ? caught.message : "Galeri gagal disimpan";
      triggerError(errMsg);
      toast.error("Gagal Menyimpan Galeri", errMsg);
    } finally {
      setBusy(false);
    }
  }

  async function handleConfirmTransition() {
    if (!selected || !targetTransition) return;
    setBusy(true);
    setError("");
    try {
      const response = await fetch(`/api/bff/media-collections/${selected.id}/transition`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ expected_version: selected.version, status: targetTransition }),
      });
      const payload = await response.json();
      if (!response.ok) throw new Error(responseError(response.status));
      setTransitionModalOpen(false);
      setSelected(payload.data);
      setDraft(fromCollection(payload.data));
      const transMsg = `Status koleksi berhasil diubah menjadi ${labels[targetTransition]}.`;
      setNotice(transMsg);
      toast.success("Status Koleksi Diperbarui", transMsg);
      await load();
    } catch (caught) {
      const transErr = caught instanceof Error ? caught.message : "Transisi status gagal";
      triggerError(transErr);
      toast.error("Transisi Status Gagal", transErr);
    } finally {
      setBusy(false);
    }
  }

  const actions = useMemo(() => {
    const result: Status[] = [];
    if (selected?.status === "draft" && canWrite) result.push("in_review");
    if (selected?.status === "in_review" && canReview) result.push("draft", "approved");
    if (selected?.status === "approved" && canReview) result.push("draft", "published");
    if (selected?.status === "published" && (canWrite || canReview)) result.push("archived");
    return result;
  }, [selected, canWrite, canReview]);

  const filteredAndSorted = useMemo(() => {
    const list = [...items];

    return list.sort((a, b) => {
      let cmp = 0;
      if (sortKey === "title") {
        cmp = a.title.localeCompare(b.title, "id");
      } else if (sortKey === "items_count") {
        cmp = a.items.length - b.items.length;
      } else if (sortKey === "status") {
        cmp = a.status.localeCompare(b.status);
      }
      return sortDirection === "asc" ? cmp : -cmp;
    });
  }, [items, sortKey, sortDirection]);

  const pagedItems = useMemo(() => {
    return filteredAndSorted;
  }, [filteredAndSorted]);

  const isSessionError =
    error &&
    (error.toLowerCase().includes("sesi") ||
      error.toLowerCase().includes("unauthorized") ||
      error.toLowerCase().includes("token"));

  return (
    <div className="admin-page space-y-6" data-cuba-page="media-gallery">
      <ContentChangeRequestLink entityType="media_collection" entityId={selected?.id} />
      {/* Top Breadcrumb & Live Context Bar */}
      <header className="admin-page-header">
        <div>
          <p className="admin-kicker">Pustaka Visual &amp; Multimedia</p>
          <h1 className="admin-page-title">Galeri Media</h1>
          <p className="admin-page-copy">
            Kelola kurasi album galeri foto dan repositori video interaktif dengan alur peninjauan editorial serta penataan aset media MinIO.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <Link
            href="/dashboard/media"
            className="admin-button-secondary text-xs"
          >
            Pustaka Berkas MinIO
          </Link>
          {canWrite && (
            <button
              type="button"
              className="admin-button flex items-center gap-2 text-xs font-bold"
              onClick={startCreate}
            >
              <AdminIcon name="plus" className="h-4 w-4" />
              Koleksi Baru
            </button>
          )}
        </div>
      </header>

      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Koleksi
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {serverTotal}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Album &amp; Hub terdaftar
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Galeri Foto
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400">
            {metrics.imageCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Album gambar/foto
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-indigo-600 dark:text-indigo-400 uppercase tracking-wider">
            Video Hub
          </p>
          <p className="mt-1 text-2xl font-black text-indigo-600 dark:text-indigo-400">
            {metrics.videoCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Kanal video interaktif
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
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-slate-600 dark:text-slate-300 uppercase tracking-wider">
            Draf
          </p>
          <p className="mt-1 text-2xl font-black text-slate-700 dark:text-slate-300">
            {metrics.draftCount}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Sedang disunting
          </p>
        </div>
      </div>

      {/* Notice Alert */}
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
          Katalog Koleksi Galeri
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
            if (!selected && !creating) startCreate();
            else setActiveTab("workspace");
          }}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "workspace"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="file" className="h-4 w-4" />
          {selected
            ? `Editor Koleksi: ${selected.title.slice(0, 24)}...`
            : "Workspace / Form Koleksi"}
        </button>
      </div>

      {/* TAB 1: KATALOG KOLEKSI (AdminDataTable) */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Daftar Koleksi Galeri &amp; Video Hub"
            description="Katalog album foto dan video publik dengan penataan aset berstandar MinIO."
            itemCount={filteredAndSorted.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul koleksi atau slug..."
            statusFilter={statusFilter}
            statusOptions={statusOptions}
            onStatusFilterChange={(s) => {
              setStatusFilter(s);
              setPage(1);
            }}
            sortKey={sortKey}
            sortScope="page"
            sortDirection={sortDirection}
            onSortChange={(key) => {
              if (sortKey === key) {
                setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
              } else {
                setSortKey(key);
                setSortDirection("asc");
              }
            }}
            loading={loading}
            error={error || undefined}
            emptyState="Tidak ada koleksi galeri yang sesuai filter."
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
                  value={kindFilter}
                  onChange={(val) => {
                    setKindFilter(val);
                    setPage(1);
                  }}
                  options={[
                    { value: "", label: "Semua Jenis Koleksi" },
                    ...kindOptions,
                  ]}
                  placeholder="Filter Jenis"
                  className="w-52"
                  triggerClassName="!h-9 text-xs"
                />
              </div>
            }
          >
            {pagedItems.map((item) => {
              const coverItem = item.items.find((i) => i.featured) || item.items[0];
              return (
                <tr
                  key={item.id}
                  className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
                >
                  {/* Cover / Jenis */}
                  <td className="py-3 px-4">
                    <div className="flex flex-col items-center justify-center gap-1.5">
                      {coverItem ? (
                        <button
                          type="button"
                          onClick={() => choose(item)}
                          className="relative h-12 w-12 rounded-lg overflow-hidden border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800 shadow-sm shrink-0 hover:ring-2 hover:ring-sky-500 transition-all cursor-pointer"
                          title={`Buka koleksi ${item.title}`}
                        >
                          {(coverItem.mime_type ? coverItem.mime_type.startsWith("image/") : item.kind === "image_gallery") ? (
                            <MediaPreviewImage
                              src={`/api/bff/media/${coverItem.media_id}/content`}
                              alt={coverItem.alt_text || coverItem.display_filename || item.title}
                              className="h-full w-full object-cover"
                            />
                          ) : (
                            <div className="flex h-full w-full items-center justify-center bg-slate-800 text-white">
                              <AdminIcon name="media" className="h-5 w-5 text-sky-400" />
                            </div>
                          )}
                          {item.kind === "video_hub" && (
                            <span className="absolute bottom-0.5 right-0.5 rounded bg-black/75 px-1 py-0.2 text-[9px] font-bold text-white leading-tight">
                              ▶
                            </span>
                          )}
                        </button>
                      ) : (
                        <button
                          type="button"
                          onClick={() => choose(item)}
                          className="flex h-12 w-12 items-center justify-center rounded-lg border border-dashed border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50 text-slate-400 hover:border-sky-400 transition-colors"
                          title="Belum ada aset media"
                        >
                          <AdminIcon name="file" className="h-5 w-5 stroke-[1.5]" />
                        </button>
                      )}
                      <span className="inline-flex items-center gap-1 rounded-md bg-slate-100 px-2 py-0.5 text-[10px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300 border border-slate-200 dark:border-slate-700 whitespace-nowrap">
                        {item.kind === "video_hub" ? "📹 Video Hub" : "🖼️ Galeri"}
                      </span>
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
                    <p className="text-[11px] font-mono text-slate-500 dark:text-slate-400 mt-0.5">
                      /{item.slug}
                    </p>
                  </td>

                  {/* Jumlah Aset */}
                  <td className="py-3 px-4 text-center">
                    <span className="inline-flex items-center gap-1 rounded-md bg-sky-50 px-2.5 py-0.5 text-xs font-bold text-sky-700 dark:bg-sky-950/60 dark:text-sky-300 border border-sky-200 dark:border-sky-900">
                      {item.items.length} Aset
                    </span>
                  </td>

                  {/* Featured */}
                  <td className="py-3 px-4 text-center">
                    {item.featured ? (
                      <span className="inline-flex items-center gap-1 rounded-full bg-yellow-100 px-2.5 py-0.5 text-[11px] font-extrabold text-yellow-800 dark:bg-yellow-950/60 dark:text-yellow-300">
                        ★ Sorotan
                      </span>
                    ) : (
                      <span className="text-xs text-slate-400">—</span>
                    )}
                  </td>

                  {/* Status */}
                  <td className="py-3 px-4 text-center">
                    <span
                      className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                        statusBadgeClasses[item.status] || "cuba-badge-neutral"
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
                    <button
                      type="button"
                      onClick={() => choose(item)}
                      className="admin-button-secondary !py-1 !px-2.5 text-xs font-bold"
                    >
                      Buka
                    </button>
                  </td>
                </tr>
              );
            })}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 2: WORKSPACE / FORM EDITOR KOLEKSI */}
      {activeTab === "workspace" && (
        <form onSubmit={save} className="space-y-6">
          {/* Section 1: Informasi Pokok Koleksi */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  1. Informasi Pokok Koleksi Media
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Judul album, jenis galeri, tautan permanen (slug), dan ringkasan konten.
                </p>
              </div>
              {selected && (
                <div className="flex items-center gap-2">
                  <span className="text-xs text-slate-500">Status:</span>
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      statusBadgeClasses[selected.status] || "cuba-badge-neutral"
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
                  Judul Koleksi Media <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.title}
                  disabled={!editable}
                  onChange={(e) => {
                    const val = e.target.value;
                    set("title", val);
                    if (creating) set("slug", slugify(val));
                  }}
                  placeholder="Contoh: Dokumentasi Pelatihan Kubernetes & DevOps 2026"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Slug URL <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.slug}
                  disabled={!editable}
                  onChange={(e) => set("slug", slugify(e.target.value))}
                  placeholder="dokumentasi-pelatihan-kubernetes"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Jenis Koleksi <span className="text-rose-500">*</span>
                </label>
                <CubaSelect2
                  value={draft.kind}
                  disabled={!editable}
                  onChange={(val) => set("kind", val as Kind)}
                  options={kindOptions}
                  placeholder="Pilih jenis..."
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Ringkasan Koleksi <span className="text-rose-500">*</span>
                </label>
                <textarea
                  rows={3}
                  value={draft.summary}
                  disabled={!editable}
                  onChange={(e) => set("summary", e.target.value)}
                  placeholder="Uraian singkat mengenai isi koleksi album foto atau seri video ini..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="md:col-span-2 pt-1">
                <label className="flex items-center gap-2.5 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={draft.featured}
                    disabled={!editable}
                    onChange={(e) => set("featured", e.target.checked)}
                    className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                  />
                  <span className="font-bold text-slate-800 dark:text-slate-200 text-xs">
                    Sematkan sebagai Koleksi Unggulan (*Featured on Homepage*)
                  </span>
                </label>
              </div>
            </div>
          </div>

          {/* Section 2: Penyusun Aset Media dalam Koleksi */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  2. Aset Media dalam Koleksi ({draft.items.length})
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Pilih berkas dari pustaka media MinIO, atur urutan tampil, dan tentukan gambar cover utama.
                </p>
              </div>
              {editable && (
                <MediaPicker
                  imageOnly={draft.kind === "image_gallery"}
                  videoOnly={draft.kind === "video_hub"}
                  buttonLabel={draft.kind === "image_gallery" ? "+ Tambah Foto dari MinIO" : "+ Tambah Video dari MinIO"}
                  onSelect={(media) => addMedia(media)}
                />
              )}
            </div>

            {draft.items.length === 0 ? (
              <div className="rounded-xl border border-dashed border-slate-300 p-8 text-center text-xs text-slate-500 dark:border-slate-700 dark:text-slate-400">
                Belum ada aset media dalam koleksi ini. Klik tombol &ldquo;Tambah Foto / Video dari MinIO&rdquo; di atas.
              </div>
            ) : (
              <div className="space-y-3">
                {draft.items.map((item, index) => (
                  <div
                    key={item.media_id}
                    className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-800 dark:bg-slate-900/60 flex flex-col md:flex-row items-start md:items-center justify-between gap-4 transition hover:border-slate-300"
                  >
                    <div className="flex items-start gap-3.5 min-w-0 flex-1">
                      <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-sky-100 text-xs font-black text-sky-800 dark:bg-sky-950/80 dark:text-sky-300">
                        {index + 1}
                      </span>

                      <div className="min-w-0 flex-1 space-y-2 text-xs">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-bold text-slate-900 dark:text-white truncate max-w-sm">
                            {item.display_filename}
                          </span>
                          <span className="rounded bg-slate-100 px-2 py-0.5 text-[10px] font-mono text-slate-600 dark:bg-slate-800 dark:text-slate-400">
                            {item.mime_type || "media"}
                          </span>
                          {item.featured && (
                            <span className="rounded bg-sky-100 px-2 py-0.5 text-[10px] font-extrabold text-sky-800 dark:bg-sky-950/80 dark:text-sky-300 border border-sky-200 dark:border-sky-800">
                              ★ Cover Utama
                            </span>
                          )}
                        </div>

                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                          <input
                            type="text"
                            placeholder="Teks Keterangan (Caption)"
                            value={item.caption || ""}
                            disabled={!editable}
                            onChange={(e) => updateItem(index, { caption: e.target.value })}
                            className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                          />
                          {draft.kind === "image_gallery" ? (
                            <input
                              type="text"
                              placeholder="Teks Aksesibilitas (Alt Text)"
                              value={item.alt_text || ""}
                              disabled={!editable}
                              onChange={(e) => updateItem(index, { alt_text: e.target.value })}
                              className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                            />
                          ) : (
                            <input
                              type="text"
                              placeholder="Transkrip video"
                              value={item.transcript || ""}
                              disabled={!editable}
                              onChange={(e) => updateItem(index, { transcript: e.target.value })}
                              className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                            />
                          )}
                        </div>
                      </div>
                    </div>

                    {/* Controls: Reorder, Featured, Delete */}
                    {editable && (
                      <div className="flex items-center gap-2 shrink-0 self-end md:self-center">
                        <div className="flex items-center gap-1 border-r border-slate-200 dark:border-slate-800 pr-2">
                          <button
                            type="button"
                            disabled={index === 0}
                            onClick={() => move(index, -1)}
                            className="admin-icon-button !h-7 !w-7"
                            title="Naikkan urutan"
                          >
                            ↑
                          </button>
                          <button
                            type="button"
                            disabled={index === draft.items.length - 1}
                            onClick={() => move(index, 1)}
                            className="admin-icon-button !h-7 !w-7"
                            title="Turunkan urutan"
                          >
                            ↓
                          </button>
                        </div>

                        {!item.featured && (
                          <button
                            type="button"
                            onClick={() => feature(index)}
                            className="rounded-lg border border-slate-200 px-2 py-1 text-[11px] font-bold text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300"
                            title="Jadikan cover utama"
                          >
                            Set Cover
                          </button>
                        )}

                        <button
                          type="button"
                          onClick={() => removeItem(index)}
                          className="rounded-lg p-1.5 text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition"
                          title="Hapus dari koleksi"
                        >
                          <AdminIcon name="trash" className="h-4 w-4" />
                        </button>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Section 3: Pengaturan SEO */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                3. Pengaturan SEO &amp; Pencarian
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Optimasi pencarian dan keterlihatan album media di mesin pencari.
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
                  placeholder={draft.summary || "Deskripsi ringkas untuk snippet pencarian"}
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
                    Izinkan mesin pencari mengindeks koleksi galeri ini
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
                      key={act}
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setTargetTransition(act);
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700 transition"
                    >
                      {act === "in_review"
                        ? "Ajukan Peninjauan"
                        : act === "approved"
                        ? "Setujui"
                        : act === "published"
                        ? "Terbitkan"
                        : act === "archived"
                        ? "Arsipkan"
                        : "Kembalikan ke Draf"}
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
                  {busy ? "Menyimpan..." : selected ? "Perbarui Koleksi" : "Simpan Draf Koleksi"}
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {/* MODAL DIALOG TRANSISI STATUS (Portal z-[100]) */}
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
                Konfirmasi Perubahan Status Koleksi
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin memindahkan koleksi galeri{" "}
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
