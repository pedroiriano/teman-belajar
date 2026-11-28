"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import {
  createNewsAction,
  getAdminNewsAction,
  getAdminNewsDetailAction,
  transitionNewsAction,
  updateNewsAction,
} from "@/app/actions/cms";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import MediaPicker from "@/components/media/MediaPicker";
import { SeoDiscoverySection } from "@/components/seo/SeoDiscoverySection";
import { CubaMarkdownEditor } from "@/components/editor/cuba-markdown-editor";
import { mediaMarkdown, mediaUsagesFromMarkdown } from "@/components/media/insertion";
import type { MediaSelection } from "@/components/media/types";
import { emptySEOValue, type SEOFormValue } from "@/components/seo/types";
import { useUnsavedChangesGuard } from "@/hooks/use-unsaved-changes-guard";

const emptySubscribe = () => () => {};

export interface NewsItem {
  id: string;
  title: string;
  slug: string;
  excerpt?: string;
  body?: string;
  status: "draft" | "in_review" | "approved" | "published" | "rejected" | "archived";
  published_at?: string | null;
  created_at?: string;
  updated_at?: string;
  version?: number;
  seo_form?: SEOFormValue;
}

interface NewsDraft {
  seo: SEOFormValue;
  title: string;
  slug: string;
  excerpt: string;
  body: string;
  seo_title: string;
  seo_description: string;
  indexable: boolean;
}



const STORAGE_KEY = "tb_admin_draft_news";

const emptyDraft: NewsDraft = {
  seo: emptySEOValue(),
  title: "",
  slug: "",
  excerpt: "",
  body: "",
  seo_title: "",
  seo_description: "",
  indexable: true,
};

function newsDraftFromDetail(item: NewsItem): NewsDraft {
  const seo = item.seo_form || emptySEOValue(item.slug);
  return { title: item.title || "", slug: item.slug || "", excerpt: item.excerpt || "", body: item.body || "", seo, seo_title: seo.seo_title, seo_description: seo.meta_description, indexable: seo.indexable === "true" };
}

const statusLabels: Record<NewsItem["status"], string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  rejected: "Perlu Revisi",
  archived: "Diarsipkan",
};

const statusBadgeClasses: Record<NewsItem["status"], string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  rejected: "cuba-badge-danger",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

const tableHeaders: ColumnHeader[] = [
  { key: "title", label: "Judul & Ringkasan Berita", sortable: true },
  { key: "status", label: "Status", sortable: true, align: "center", width: "w-32" },
  { key: "published_at", label: "Tanggal Publikasi", sortable: true, align: "center", width: "w-36" },
  { key: "updated_at", label: "Terakhir Diperbarui", sortable: true, align: "center", width: "w-36" },
  { key: "actions", label: "Aksi", align: "right", width: "w-36" },
];

const statusFilterOptions = [
  { value: "all", label: "Semua Status" },
  { value: "draft", label: "Draf" },
  { value: "in_review", label: "Peninjauan" },
  { value: "approved", label: "Disetujui" },
  { value: "published", label: "Terbit" },
  { value: "rejected", label: "Perlu Revisi" },
  { value: "archived", label: "Diarsipkan" },
];

const slugify = (value: string) =>
  value
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "")
    .slice(0, 160);

export default function NewsAdminPage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">("catalog");

  // Data State
  const [newsList, setNewsList] = useState<NewsItem[]>([]);
  const [roles, setRoles] = useState<string[]>([]);
  const [selected, setSelected] = useState<NewsItem | null>(null);

  // Draft state with lazy session storage initialization
  const [draft, setDraft] = useState<NewsDraft>(() => {
    if (typeof window === "undefined") return emptyDraft;
    try {
      const saved = sessionStorage.getItem(STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed && typeof parsed === "object" && parsed.title) return {...emptyDraft, ...parsed};
      }
    } catch { /* Ignore invalid cached draft. */ }
    return emptyDraft;
  });

  const [creating, setCreating] = useState(false);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Filters & Pagination
  const [query, setQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [serverTotal, setServerTotal] = useState(0);
  const [sortKey, setSortKey] = useState<string>("updated_at");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");

  // Modal State for Transitions
  const [transitionModalOpen, setTransitionModalOpen] = useState(false);
  const [targetTransition, setTargetTransition] = useState<NewsItem["status"] | null>(null);

  const errorRef = useRef<HTMLDivElement>(null);
  const editorSelection = useRef<[number, number] | null>(null);
  const [savedDraft, setSavedDraft] = useState<NewsDraft | null>(null);
  const [saveIncomplete, setSaveIncomplete] = useState(false);

  // Permissions
  const canWrite = roles.some((role) =>
    ["Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Portal Administrator", "Reviewer"].includes(role)
  );

  const editable = canWrite && (!selected || selected.status !== "published" || canReview);

  // Load news list
  const loadData = useCallback(async () => {
    setLoading(true);
    const res = await getAdminNewsAction({page, pageSize});
    setLoading(false);

    if (res.success && res.data) {
      setNewsList(res.data);
      setServerTotal(res.pagination?.total ?? res.data.length);
      setPage(current => Math.min(current, Math.max(1, res.pagination?.total_pages ?? 1)));
      setRoles(res.roles || []);
    } else {
      setError(res.error || "Gagal memuat berita dan informasi");
    }
  }, [page, pageSize]);

  useAdminLiveData(loadData);

  useEffect(() => {
    let active = true;
    void getAdminNewsAction({page, pageSize}).then((res) => {
      if (!active) return;
      setLoading(false);
      if (res.success && res.data) {
        setNewsList(res.data);
        setServerTotal(res.pagination?.total ?? res.data.length);
      setPage(current => Math.min(current, Math.max(1, res.pagination?.total_pages ?? 1)));
        setRoles(res.roles || []);
      } else {
        setError(res.error || "Gagal memuat berita dan informasi");
      }
    });

    return () => {
      active = false;
    };
  }, [page, pageSize]);

  // Check URL query param for deep-linking (?id=...)
  useEffect(() => {
    if (typeof window === "undefined") return;
    const urlParams = new URLSearchParams(window.location.search);
    const idParam = urlParams.get("id");
    if (!idParam) {
      if (urlParams.get("create") === "true") {
        const frame = window.requestAnimationFrame(() => { setCreating(true); setActiveTab("workspace"); });
        return () => window.cancelAnimationFrame(frame);
      }
      return;
    }

    let active = true;
    void getAdminNewsDetailAction(idParam).then((res) => {
      if (!active) return;
      if (res.success && res.data) {
        const detail = res.data;
        setSelected(detail);
        setCreating(false);
        const next = newsDraftFromDetail(detail);
        setDraft(next); setSavedDraft(next); setSaveIncomplete(false); setActiveTab("workspace");
      }
    });

    return () => {
      active = false;
    };
  }, []);

  // Auto-save draft changes to sessionStorage
  useEffect(() => {
    if (!mounted || !creating) return;
    try {
      if (draft.title || draft.body) sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
    } catch { /* Ignore unavailable session storage. */ }
  }, [mounted, creating, draft]);

  // Modal ESC key and double-scroll lock listener
  useEffect(() => {
    if (!transitionModalOpen) return;
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        setTransitionModalOpen(false);
      }
    };
    document.addEventListener("keydown", handleKeyDown);
    const originalOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.body.style.overflow = originalOverflow;
    };
  }, [transitionModalOpen, busy]);

  // Unsaved changes dirty tracking for form resilience
  const isDirty = useMemo(() => {
    if (activeTab !== "workspace" || busy) return false;
    if (creating) {
      return Boolean(draft.title.trim() || draft.body.trim() || draft.excerpt.trim());
    }
    if (selected) return !savedDraft || JSON.stringify(draft) !== JSON.stringify(savedDraft);
    return false;
  }, [activeTab, busy, creating, selected, draft, savedDraft]);

  const { confirmLeave } = useUnsavedChangesGuard({ isDirty });
  const transitionBlocked = busy || (activeTab === "workspace" && (isDirty || saveIncomplete));

  // Metrics Calculation
  const metrics = useMemo(() => {
    const total = newsList.length;
    const published = newsList.filter((n) => n.status === "published").length;
    const inReview = newsList.filter((n) => ["in_review", "approved"].includes(n.status)).length;
    const draftAndArchived = newsList.filter((n) => ["draft", "rejected", "archived"].includes(n.status)).length;
    return { total, published, inReview, draftAndArchived };
  }, [newsList]);

  // Filter & Sort news items
  const filteredNews = useMemo(() => {
    const q = query.trim().toLowerCase();
    return newsList
      .filter((n) => {
        if (statusFilter !== "all" && n.status !== statusFilter) return false;
        if (!q) return true;
        return (
          n.title.toLowerCase().includes(q) ||
          n.slug.toLowerCase().includes(q) ||
          (n.excerpt && n.excerpt.toLowerCase().includes(q))
        );
      })
      .sort((a, b) => {
        const factor = sortDirection === "asc" ? 1 : -1;
        if (sortKey === "title") return a.title.localeCompare(b.title) * factor;
        if (sortKey === "status") return a.status.localeCompare(b.status) * factor;
        if (sortKey === "published_at") {
          const dateA = a.published_at ? new Date(a.published_at).getTime() : 0;
          const dateB = b.published_at ? new Date(b.published_at).getTime() : 0;
          return (dateA - dateB) * factor;
        }
        const dateA = a.updated_at ? new Date(a.updated_at).getTime() : 0;
        const dateB = b.updated_at ? new Date(b.updated_at).getTime() : 0;
        return (dateA - dateB) * factor;
      });
  }, [newsList, query, statusFilter, sortKey, sortDirection]);

  // Paginated slices
  const paginatedNews = useMemo(() => {
    return filteredNews;
  }, [filteredNews]);

  // Handle Sort Toggle
  const handleSort = (key: string) => {
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("asc");
    }
    setPage(1);
  };

  // Draft Mutator
  const setField = <K extends keyof NewsDraft>(key: K, value: NewsDraft[K]) => {
    setDraft((prev) => {
      const next = { ...prev, [key]: value };
      if (key === "title" && (!selected || creating) && (!prev.slug || prev.slug === slugify(prev.title))) {
        next.slug = slugify(value as string);
      }
      return next;
    });
  };

  // Media Insertion Helper
  const handleInsertMedia = (selection: MediaSelection) => {
    const [start, end] = editorSelection.current || [draft.body.length, draft.body.length];
    const block = "\n" + mediaMarkdown(selection) + "\n";
    setField("body", draft.body.slice(0, start) + block + draft.body.slice(end));
    editorSelection.current = [start + block.length, start + block.length];
  };

  // Switch to creating mode
  const startCreate = () => {
    if (activeTab === "workspace" && !confirmLeave()) return;
    setSelected(null);
    setSavedDraft(null); setSaveIncomplete(false); editorSelection.current = null;
    setCreating(true);
    setError("");
    setNotice("");
    
    try {
      const saved = sessionStorage.getItem(STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed && typeof parsed === "object" && parsed.title) {
          setDraft({...emptyDraft, ...parsed});
          setActiveTab("workspace");
          return;
        }
      }
    } catch { /* Ignore invalid cached draft. */ }
    setDraft(emptyDraft);
    setActiveTab("workspace");
  };

  // Switch to edit existing article
  const openEditor = async (item: NewsItem) => {
    if (activeTab === "workspace" && !confirmLeave()) return;
    setError(""); setNotice(""); setBusy(true);
    try {
      const result = await getAdminNewsDetailAction(item.id);
      if (!result.success || !result.data) throw new Error(result.error || "Detail berita belum dapat dimuat.");
      const next = newsDraftFromDetail(result.data);
      setSelected(result.data); setCreating(false); setDraft(next); setSavedDraft(next); setSaveIncomplete(false);
      editorSelection.current = null;
      setActiveTab("workspace");
    } catch (error) {
      setError(error instanceof Error ? error.message : "Detail berita belum dapat dimuat. Coba lagi.");
    } finally { setBusy(false); }
  };

  const rememberSavedNews = (item: NewsItem) => {
    setSelected(item); setCreating(false);
    const params = new URLSearchParams(window.location.search);
    params.delete("create"); params.set("id", item.id); params.set("tab", "workspace");
    window.history.replaceState(null, "", window.location.pathname + "?" + params.toString());
  };

  // Save or Update handler
  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!draft.title.trim()) {
      setError("Judul berita tidak boleh kosong.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }
    if (!draft.slug.trim()) {
      setError("Slug URL berita tidak boleh kosong.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }

    if (!draft.body.trim()) { setError("Isi berita tidak boleh kosong."); errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" }); return; }
    setBusy(true);
    setError("");
    setNotice("");

    const seoPayload: SEOFormValue = {
      ...draft.seo,
      slug: draft.slug.trim(),
      seo_title: draft.seo_title.trim() || draft.title.trim(),
      meta_description: draft.seo_description.trim() || draft.excerpt.trim(),
      indexable: draft.indexable ? "true" : "false",
    };

    const mediaUsages = mediaUsagesFromMarkdown(draft.body);

    try {
      if (selected && !creating) {
        const updateRes = await updateNewsAction(selected.id, {
          title: draft.title.trim(),
          slug: draft.slug.trim(),
          excerpt: draft.excerpt.trim(),
          body: draft.body,
          expected_version: selected.version || 1,
          seo: seoPayload,
          media_usages: mediaUsages,
        });

        if (updateRes.data) rememberSavedNews(updateRes.data);
        if (!updateRes.success) {
          if (updateRes.data) setSaveIncomplete(true);
          throw new Error(updateRes.error || "Gagal memperbarui berita");
        }

        setNotice("Berita berhasil diperbarui.");
        await loadData();
        setSavedDraft(draft); setSaveIncomplete(false);
      } else {
        const createRes = await createNewsAction({
          title: draft.title.trim(),
          slug: draft.slug.trim(),
          excerpt: draft.excerpt.trim(),
          body: draft.body,
          seo: seoPayload,
          media_usages: mediaUsages,
        });

        if (createRes.data) rememberSavedNews(createRes.data);
        if (!createRes.success) {
          if (createRes.data) setSaveIncomplete(true);
          throw new Error(createRes.error || "Gagal membuat berita");
        }

        

        try { sessionStorage.removeItem(STORAGE_KEY); } catch { /* Ignore unavailable session storage. */ }
        setNotice("Berita draf baru berhasil disimpan.");
        await loadData();
        setSavedDraft(draft); setSaveIncomplete(false);
      }
    } catch (err: any) {
      const msg = err?.message || "Terjadi kesalahan saat menyimpan berita.";
      setError(msg);
      setTimeout(() => {
        errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      }, 50);
    } finally {
      setBusy(false);
    }
  };

  // Execute transition
  const executeTransition = async (target: NewsItem["status"]) => {
    if (!selected) return;
    if (activeTab === "workspace" && (isDirty || saveIncomplete)) { setError("Simpan perubahan dan selesaikan relasi media/SEO sebelum mengubah status berita."); return; }
    setBusy(true);
    setError("");

    try {
      const res = await transitionNewsAction(selected.id, target);
      if (!res.success) {
        throw new Error(res.error || "Gagal melakukan transisi status berita");
      }

      if (res.data) setSelected(res.data);
      setNotice(`Status berita berhasil diubah menjadi ${statusLabels[target]}.`);
      setTransitionModalOpen(false);
      await loadData();
      if (activeTab !== "workspace") setActiveTab("catalog");
    } catch (err: any) {
      setError(err?.message || "Gagal melakukan transisi status.");
    } finally {
      setBusy(false);
    }
  };

  const isSessionExpired = (msg: string) =>
    /sesi|token|unauthorized|401|403|login|kedaluwarsa|konflik/i.test(msg);

  return (
    <div className="admin-page space-y-6">
      <ContentChangeRequestLink entityType="news" entityId={selected?.id} />
      {/* Top Header */}
      <div className="admin-page-header flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between border-b border-slate-200/70 dark:border-slate-800 pb-5">
        <div>
          <div className="flex items-center gap-2 text-xs font-semibold text-sky-700 dark:text-sky-400 uppercase tracking-wider mb-1">
            <AdminIcon name="news" className="h-4 w-4" />
            <span>Manajemen Konten Publik</span>
          </div>
          <h1 className="admin-page-title text-2xl font-black tracking-tight text-slate-900 dark:text-white">
            Berita &amp; Informasi
          </h1>
          <p className="admin-page-copy text-sm text-slate-600 dark:text-slate-400 mt-1">
            Kelola publikasi siaran pers, artikel berkala, pembaruan program, dan dokumentasi keterbukaan informasi.
          </p>
        </div>

        <div className="flex items-center gap-3">
          {activeTab === "catalog" ? (
            canWrite && (
              <button
                type="button"
                onClick={startCreate}
                className="admin-button flex items-center gap-2 text-xs font-bold !py-2.5 !px-4 shadow-sm"
              >
                <AdminIcon name="plus" className="h-4 w-4" />
                <span>Buat Berita Baru</span>
              </button>
            )
          ) : (
            <button
              type="button"
              onClick={() => {
                if (confirmLeave()) {
                  setActiveTab("catalog");
                }
              }}
              className="admin-button-secondary flex items-center gap-2 text-xs font-bold !py-2.5 !px-4"
            >
              <AdminIcon name="list" className="h-4 w-4" />
              <span>Kembali ke Direktori</span>
            </button>
          )}
        </div>
      </div>

      {/* Overview Metrics Cards */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-sky-500">
          <div className="rounded-xl bg-sky-50 dark:bg-sky-950/60 p-2.5 text-sky-600 dark:text-sky-400">
            <AdminIcon name="news" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Total Berita</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.total}</p>
          </div>
        </div>

        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-emerald-500">
          <div className="rounded-xl bg-emerald-50 dark:bg-emerald-950/60 p-2.5 text-emerald-600 dark:text-emerald-400">
            <AdminIcon name="check" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Berita Terbit</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.published}</p>
          </div>
        </div>

        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-sky-400">
          <div className="rounded-xl bg-sky-50 dark:bg-sky-950/60 p-2.5 text-sky-600 dark:text-sky-400">
            <AdminIcon name="clock" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Dalam Peninjauan</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.inReview}</p>
          </div>
        </div>

        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-slate-400">
          <div className="rounded-xl bg-slate-100 dark:bg-slate-800 p-2.5 text-slate-500">
            <AdminIcon name="edit" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Draf &amp; Arsip</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.draftAndArchived}</p>
          </div>
        </div>
      </div>

      {/* Notice Alert */}
      {notice && (
        <div className="cuba-alert cuba-alert-success flex items-center justify-between p-3.5 rounded-xl text-xs font-medium bg-emerald-50 text-emerald-800 border border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-800">
          <div className="flex items-center gap-2">
            <AdminIcon name="check" className="h-4 w-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
            <span>{notice}</span>
          </div>
          <button
            type="button"
            onClick={() => setNotice("")}
            className="text-emerald-600 hover:text-emerald-800 dark:text-emerald-400"
          >
            <AdminIcon name="close" className="h-4 w-4" />
          </button>
        </div>
      )}

      {/* Error Alert */}
      {error && (
        <div
          ref={errorRef}
          id="form-error-alert"
          tabIndex={-1}
          className="cuba-alert cuba-alert-danger p-3.5 rounded-xl text-xs font-medium bg-rose-50 text-rose-800 border border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-800 focus:outline-none"
        >
          <div className="flex items-start justify-between gap-2">
            <div className="flex items-start gap-2">
              <AdminIcon name="close" className="h-4 w-4 text-rose-600 dark:text-rose-400 shrink-0 mt-0.5" />
              <div>
                <strong className="font-bold block mb-0.5">Peringatan:</strong>
                <span>{error}</span>
                {isSessionExpired(error) && (
                  <div className="mt-2">
                    <button
                      type="button"
                      onClick={() => window.location.reload()}
                      className="rounded-lg bg-rose-700 px-3 py-1 font-bold text-white shadow hover:bg-rose-800 transition text-[11px]"
                    >
                      Muat Ulang Halaman &amp; Masuk Ulang
                    </button>
                  </div>
                )}
              </div>
            </div>
            <button
              type="button"
              onClick={() => setError("")}
              className="text-rose-600 hover:text-rose-800 dark:text-rose-400"
            >
              <AdminIcon name="close" className="h-4 w-4" />
            </button>
          </div>
        </div>
      )}

      {/* Navigation Tabs */}
      <div className="flex border-b border-slate-200 dark:border-slate-800 gap-6">
        <button
          type="button"
          onClick={() => {
            if (activeTab === "workspace" && !confirmLeave()) return;
            setActiveTab("catalog");
          }}
          className={`pb-3 text-xs font-black uppercase tracking-wider transition border-b-2 flex items-center gap-2 ${
            activeTab === "catalog"
              ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
              : "border-transparent text-slate-500 hover:text-slate-800 dark:hover:text-slate-300"
          }`}
        >
          <AdminIcon name="list" className="h-4 w-4" />
          Direktori Berita ({filteredNews.length})
        </button>

        <button
          type="button"
          onClick={() => setActiveTab("workspace")}
          className={`pb-3 text-xs font-black uppercase tracking-wider transition border-b-2 flex items-center gap-2 ${
            activeTab === "workspace"
              ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
              : "border-transparent text-slate-500 hover:text-slate-800 dark:hover:text-slate-300"
          }`}
        >
          <AdminIcon name="edit" className="h-4 w-4" />
          {selected
            ? `Workspace: ${selected.title.slice(0, 30)}${selected.title.length > 30 ? "..." : ""}`
            : creating
            ? "Workspace: Draf Baru"
            : "Workspace Editor"}
        </button>
      </div>

      {/* TAB 1: CATALOG / DIREKTORI */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Direktori Berita"
            description="Kelola seluruh publikasi siaran pers dan naskah berita platform Teman Belajar."
            itemCount={filteredNews.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul, ringkasan, atau slug..."
            statusFilter={statusFilter}
            statusOptions={statusFilterOptions}
            onStatusFilterChange={(val) => {
              setStatusFilter(val);
              setPage(1);
            }}
            sortKey={sortKey}
            sortScope="page"
            searchScope="page"
            sortDirection={sortDirection}
            onSortChange={handleSort}
            loading={loading}
            emptyState={
              loading
                ? "Memuat data berita..."
                : query || statusFilter !== "all"
                ? "Tidak ada berita yang cocok dengan filter."
                : "Belum ada berita yang disusun. Mulai dengan membuat berita baru."
            }
            page={page}
            pageSize={pageSize}
            total={serverTotal}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
          >
            {paginatedNews.map((item) => (
              <tr
                key={item.id}
                className="hover:bg-slate-50/60 dark:hover:bg-slate-800/40 transition-colors cursor-pointer"
                onClick={() => openEditor(item)}
              >
                <td className="px-4 py-3.5 align-middle">
                  <div className="space-y-1 max-w-lg">
                    <p className="font-bold text-slate-900 dark:text-white text-xs leading-snug hover:text-sky-600 dark:hover:text-sky-400">
                      {item.title}
                    </p>
                    <p className="text-[11px] text-slate-500 dark:text-slate-400 font-mono">
                      /{item.slug}
                    </p>
                    {item.excerpt && (
                      <p className="text-xs text-slate-600 dark:text-slate-400 line-clamp-1">
                        {item.excerpt}
                      </p>
                    )}
                  </div>
                </td>

                <td className="px-4 py-3.5 align-middle text-center">
                  <span
                    className={`inline-block px-2.5 py-1 rounded-full text-[11px] font-bold uppercase tracking-wider ${
                      statusBadgeClasses[item.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {statusLabels[item.status] || item.status}
                  </span>
                </td>

                <td className="px-4 py-3.5 align-middle text-center text-xs text-slate-600 dark:text-slate-400 font-mono">
                  {item.published_at
                    ? new Date(item.published_at).toLocaleDateString("id-ID", {
                        day: "numeric",
                        month: "short",
                        year: "numeric",
                      })
                    : "—"}
                </td>

                <td className="px-4 py-3.5 align-middle text-center text-xs text-slate-600 dark:text-slate-400 font-mono">
                  {item.updated_at
                    ? new Date(item.updated_at).toLocaleDateString("id-ID", {
                        day: "numeric",
                        month: "short",
                        year: "numeric",
                        hour: "2-digit",
                        minute: "2-digit",
                      })
                    : "—"}
                </td>

                <td
                  className="px-4 py-3.5 align-middle text-right"
                  onClick={(e) => e.stopPropagation()}
                >
                  <div className="flex items-center justify-end gap-1.5">
                    <button
                      type="button"
                      onClick={() => openEditor(item)}
                      className="p-1.5 rounded-lg text-sky-600 hover:bg-sky-50 dark:text-sky-400 dark:hover:bg-sky-950/60 transition"
                      title="Buka Workspace &amp; Edit"
                    >
                      <AdminIcon name="edit" className="h-4 w-4" />
                    </button>

                    {item.status === "draft" && (
                      <button disabled={transitionBlocked}
                        type="button"
                        onClick={() => {
                          setSelected(item);
                          setTargetTransition("in_review");
                          setTransitionModalOpen(true);
                        }}
                        className="px-2 py-1 rounded-md text-[11px] font-bold bg-yellow-50 text-yellow-800 border border-yellow-200 hover:bg-yellow-100 dark:bg-yellow-950/60 dark:text-yellow-300 dark:border-yellow-900 transition"
                      >
                        Ajukan
                      </button>
                    )}

                    {item.status === "in_review" && canReview && (
                      <button disabled={transitionBlocked}
                        type="button"
                        onClick={() => {
                          setSelected(item);
                          setTargetTransition("approved");
                          setTransitionModalOpen(true);
                        }}
                        className="px-2 py-1 rounded-md text-[11px] font-bold bg-sky-50 text-sky-800 border border-sky-200 hover:bg-sky-100 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-900 transition"
                      >
                        Setujui
                      </button>
                    )}

                    {["approved", "in_review", "draft"].includes(item.status) && (
                      <button disabled={transitionBlocked}
                        type="button"
                        onClick={() => {
                          setSelected(item);
                          setTargetTransition("published");
                          setTransitionModalOpen(true);
                        }}
                        className="px-2 py-1 rounded-md text-[11px] font-bold bg-emerald-50 text-emerald-800 border border-emerald-200 hover:bg-emerald-100 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-900 transition"
                      >
                        Terbitkan
                      </button>
                    )}

                    {item.status === "published" && (
                      <button disabled={transitionBlocked}
                        type="button"
                        onClick={() => {
                          setSelected(item);
                          setTargetTransition("archived");
                          setTransitionModalOpen(true);
                        }}
                        className="px-2 py-1 rounded-md text-[11px] font-bold bg-slate-100 text-slate-700 border border-slate-200 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700 transition"
                      >
                        Arsipkan
                      </button>
                    )}
                  </div>
                </td>
              </tr>
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 2: WORKSPACE & EDITOR */}
      {activeTab === "workspace" && (
        <form onSubmit={handleSave} className="space-y-6">

          {/* Header Workspace */}
          <div className="admin-card p-5 flex flex-col md:flex-row items-start md:items-center justify-between gap-4 border-l-4 border-l-sky-600">
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <span className="text-xs font-bold uppercase tracking-wider text-sky-700 dark:text-sky-400">
                  {selected ? "Mode Edit Berita" : "Mode Buat Berita"}
                </span>
                {selected && (
                  <span
                    className={`px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider ${
                      statusBadgeClasses[selected.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {statusLabels[selected.status] || selected.status}
                  </span>
                )}
              </div>
              <h2 className="text-lg font-black text-slate-900 dark:text-white">
                {draft.title || (creating ? "Judul Berita Belum Diisi" : "Pilih Berita")}
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400 font-mono">
                Slug: /{draft.slug || "slug-otomatis"}
                {selected?.version && ` • Versi Konten: v${selected.version}`}
              </p>
            </div>

            <div className="flex items-center gap-2">
              {creating && (
                <button
                  type="button"
                  onClick={() => {
                    
                    try { sessionStorage.removeItem(STORAGE_KEY); } catch { /* Ignore unavailable session storage. */ }
                    setDraft(emptyDraft);
                  }}
                  className="admin-button-secondary text-xs"
                >
                  Reset Form
                </button>
              )}
              <button
                type="button"
                onClick={() => setActiveTab("catalog")}
                className="admin-button-secondary text-xs"
              >
                Tutup Workspace
              </button>
            </div>
          </div>

          {/* Editor Grid Form */}
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            {/* Main Content Column */}
            <div className="lg:col-span-2 space-y-6">
              {/* Title & Excerpt Card */}
              <div className="admin-card p-5 space-y-4">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="edit" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Informasi &amp; Naskah Berita
                </h3>

                <div className="space-y-1.5">
                  <label htmlFor="news-title" className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                    Judul Publikasi <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="text"
                    required
                    id="news-title"
                    value={draft.title}
                    disabled={!editable}
                    onChange={(e) => setField("title", e.target.value)}
                    placeholder="Contoh: Teman Belajar Luncurkan Fitur Microlearning Terpadu"
                    className="admin-input text-sm w-full font-bold"
                  />
                </div>

                <div className="space-y-1.5">
                  <label htmlFor="news-slug" className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                    Slug URL Publik <span className="text-rose-500">*</span>
                  </label>
                  <div className="flex items-center rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 px-3 py-2">
                    <span className="text-xs text-slate-400 font-mono">/news/</span>
                    <input
                      type="text"
                      required
                      id="news-slug"
                      value={draft.slug}
                      disabled={!editable}
                      onChange={(e) => setField("slug", slugify(e.target.value))}
                      className="bg-transparent text-xs font-mono text-slate-800 dark:text-slate-200 focus:outline-none w-full ml-1"
                    />
                  </div>
                </div>

                <div className="space-y-1.5">
                  <label htmlFor="news-excerpt" className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                    Ringkasan Utama (Excerpt)
                  </label>
                  <textarea
                    rows={3}
                    id="news-excerpt"
                    value={draft.excerpt}
                    disabled={!editable}
                    onChange={(e) => setField("excerpt", e.target.value)}
                    placeholder="Tulis ringkasan singkat 1-2 kalimat untuk kartu pratinjau berita..."
                    className="admin-input text-xs w-full"
                  />
                </div>
              </div>

              {/* Markdown Content Editor */}
              <div className="admin-card p-5 space-y-3">
                <div className="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-slate-800">
                  <div>
                    <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                      <AdminIcon name="file" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                      Isi Berita
                    </h3>
                    <p className="text-xs text-slate-500 dark:text-slate-400">
                      Tulis berita dan lihat hasilnya langsung. Media disisipkan pada posisi kursor.
                    </p>
                  </div>
                </div>

                <CubaMarkdownEditor
                  id="news-markdown-editor"
                  initialMode="split"
                  onSelectionChange={(start, end) => { editorSelection.current = [start, end]; }}
                  label="Badan Konten Artikel"
                  required
                  value={draft.body}
                  onChange={(val) => setField("body", val)}
                  rows={16}
                  disabled={!editable}
                  placeholder="Mulai menulis badan berita di sini..."
                  mediaPickerSlot={editable && !busy ? (
                    <MediaPicker
                      buttonLabel="Sisipkan Media"
                      onSelect={handleInsertMedia}
                    />
                  ) : null}
                />
              </div>
            </div>

            {/* Sidebar Meta & SEO Column */}
            <div className="space-y-6">
              {/* Publication Status Info */}
              <div className="admin-card p-5 space-y-4">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="clock" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Status &amp; Publikasi
                </h3>

                <div className="space-y-3 text-xs">
                  <div>
                    <span className="text-slate-500 dark:text-slate-400 block mb-1">Status Alur Kerja:</span>
                    <span
                      className={`inline-block px-3 py-1 rounded-full text-xs font-bold uppercase tracking-wider ${
                        selected
                          ? statusBadgeClasses[selected.status] || "cuba-badge-neutral"
                          : "cuba-badge-neutral"
                      }`}
                    >
                      {selected ? statusLabels[selected.status] : "Draf Baru"}
                    </span>
                  </div>

                  {selected?.published_at && (
                    <div>
                      <span className="text-slate-500 dark:text-slate-400 block mb-0.5">Tanggal Terbit:</span>
                      <span className="font-mono text-slate-800 dark:text-slate-200">
                        {new Date(selected.published_at).toLocaleString("id-ID")}
                      </span>
                    </div>
                  )}

                  {selected?.updated_at && (
                    <div>
                      <span className="text-slate-500 dark:text-slate-400 block mb-0.5">Terakhir Disimpan:</span>
                      <span className="font-mono text-slate-800 dark:text-slate-200">
                        {new Date(selected.updated_at).toLocaleString("id-ID")}
                      </span>
                    </div>
                  )}
                </div>
              </div>

              {/* SEO & Discoverability */}
              <SeoDiscoverySection
                value={{ ...draft.seo, slug: draft.slug, seo_title: draft.seo_title, meta_description: draft.seo_description, indexable: String(draft.indexable) }}
                onChange={(seo) => setDraft(prev => ({ ...prev, seo, slug: slugify(seo.slug), seo_title: seo.seo_title, seo_description: seo.meta_description, indexable: seo.indexable === "true" }))}
                contentTitle={draft.title} contentSummary={draft.excerpt} contentBody={draft.body} routePrefix="/news/" disabled={!editable || busy} compact
              />
            </div>
          </div>

          {/* Sticky Actions Footer Bar */}
          <div className="admin-card p-4 flex flex-col sm:flex-row items-center justify-between gap-4 sticky bottom-4 z-10 shadow-lg border-sky-100 dark:border-sky-950/60">
            <div className="flex items-center gap-3">
              <button
                type="button"
                onClick={() => setActiveTab("catalog")}
                className="admin-button-secondary text-xs"
              >
                Kembali ke Direktori
              </button>

              {selected && (
                <div className="flex items-center gap-1.5 border-l border-slate-200 dark:border-slate-800 pl-3">
                  {selected.status === "draft" && (
                    <button
                      type="button"
                      disabled={transitionBlocked}
                      onClick={() => {
                        setTargetTransition("in_review");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-yellow-200 bg-yellow-50 px-3 py-1.5 text-xs font-bold text-yellow-800 hover:bg-yellow-100 dark:border-yellow-900 dark:bg-yellow-950/60 dark:text-yellow-300 transition"
                    >
                      Ajukan Peninjauan
                    </button>
                  )}
                  {selected.status === "in_review" && canReview && (
                    <button
                      type="button"
                      disabled={transitionBlocked}
                      onClick={() => {
                        setTargetTransition("approved");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-sky-200 bg-sky-50 px-3 py-1.5 text-xs font-bold text-sky-800 hover:bg-sky-100 dark:border-sky-900 dark:bg-sky-950/60 dark:text-sky-300 transition"
                    >
                      Setujui Berita
                    </button>
                  )}
                  {["approved", "in_review", "draft"].includes(selected.status) && (
                    <button
                      type="button"
                      disabled={transitionBlocked}
                      onClick={() => {
                        setTargetTransition("published");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-bold text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900 dark:bg-emerald-950/60 dark:text-emerald-300 transition"
                    >
                      Terbitkan Berita
                    </button>
                  )}
                  {selected.status === "published" && (
                    <button
                      type="button"
                      disabled={transitionBlocked}
                      onClick={() => {
                        setTargetTransition("archived");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-800 dark:text-slate-300 transition"
                    >
                      Arsipkan Berita
                    </button>
                  )}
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
                  {busy
                    ? "Menyimpan..."
                    : selected
                    ? "Simpan Perubahan Berita"
                    : "Simpan Draf Berita"}
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {/* Modal Dialog for Status Transitions */}
      {mounted && transitionModalOpen && targetTransition && selected && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setTransitionModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-700 dark:bg-slate-900 animate-in fade-in zoom-in-95 duration-150"
              onClick={(e) => e.stopPropagation()}
            >
              <div className="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="clock" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Konfirmasi Transisi Status
                </h3>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setTransitionModalOpen(false)}
                  className="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
                >
                  <AdminIcon name="close" className="h-4 w-4" />
                </button>
              </div>

              <div className="py-4 space-y-3 text-xs text-slate-600 dark:text-slate-300">
                <p>
                  Anda akan mengubah status berita{" "}
                  <strong className="text-slate-900 dark:text-white">{selected.title}</strong>{" "}
                  menjadi:
                </p>
                <div className="flex items-center justify-center p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60">
                  <span
                    className={`px-3 py-1.5 rounded-full text-xs font-black uppercase tracking-wider ${
                      statusBadgeClasses[targetTransition] || "cuba-badge-neutral"
                    }`}
                  >
                    {statusLabels[targetTransition]}
                  </span>
                </div>
                <p className="text-[11px] text-slate-500 dark:text-slate-400">
                  Tindakan ini akan mempengaruhi keterlihatan artikel pada portal publik Teman Belajar.
                </p>
              </div>

              <div className="flex items-center justify-end gap-2 pt-3 border-t border-slate-100 dark:border-slate-800">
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
                  onClick={() => executeTransition(targetTransition)}
                  className="admin-button text-xs !py-2 !px-4"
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
