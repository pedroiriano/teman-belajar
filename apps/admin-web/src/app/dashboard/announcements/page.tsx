"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import {
  createAnnouncementAction,
  getAdminAnnouncementsAction,
  getAdminAnnouncementDetailAction,
  transitionAnnouncementAction,
  updateAnnouncementAction,
} from "@/app/actions/cms";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import MediaPicker from "@/components/media/MediaPicker";
import { CubaMarkdownEditor } from "@/components/editor/cuba-markdown-editor";
import { mediaMarkdown, mediaUsagesFromMarkdown } from "@/components/media/insertion";
import type { MediaSelection } from "@/components/media/types";
import { emptySEOValue, type SEOFormValue } from "@/components/seo/types";
import { useUnsavedChangesGuard } from "@/hooks/use-unsaved-changes-guard";

const emptySubscribe = () => () => {};

export interface AnnouncementItem {
  id: string;
  title: string;
  slug: string;
  body?: string;
  status: "draft" | "in_review" | "approved" | "published" | "rejected" | "archived";
  start_at?: string | null;
  end_at?: string | null;
  published_at?: string | null;
  created_at?: string;
  updated_at?: string;
  version?: number;
}

interface AnnouncementDraft {
  title: string;
  slug: string;
  body: string;
  start_at: string;
  end_at: string;
  seo_title: string;
  seo_description: string;
  indexable: boolean;
}



const STORAGE_KEY = "tb_admin_draft_announcements";

const emptyDraft: AnnouncementDraft = {
  title: "",
  slug: "",
  body: "",
  start_at: "",
  end_at: "",
  seo_title: "",
  seo_description: "",
  indexable: true,
};

const statusLabels: Record<AnnouncementItem["status"], string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  rejected: "Perlu Revisi",
  archived: "Diarsipkan",
};

const statusBadgeClasses: Record<AnnouncementItem["status"], string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  rejected: "cuba-badge-danger",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

function getAnnouncementDisplayState(item: AnnouncementItem, now: number): {
  state: string;
  label: string;
  badgeClass: string;
} {
  if (item.status === "published") {
    if (item.end_at && now > 0 && new Date(item.end_at).getTime() < now) {
      return {
        state: "ended",
        label: "Selesai Tayang",
        badgeClass:
          "cuba-badge-neutral !bg-slate-100 !text-slate-700 dark:!bg-slate-800 dark:!text-slate-300 border border-slate-300/80 dark:border-slate-700",
      };
    }
    if (item.start_at && now > 0 && new Date(item.start_at).getTime() > now) {
      return {
        state: "upcoming",
        label: "Menunggu Jadwal",
        badgeClass: "cuba-badge-primary",
      };
    }
    return {
      state: "broadcasting",
      label: "Sedang Tayang",
      badgeClass: "cuba-badge-success",
    };
  }

  return {
    state: item.status,
    label: statusLabels[item.status] || item.status,
    badgeClass: statusBadgeClasses[item.status] || "cuba-badge-neutral",
  };
}

const tableHeaders: ColumnHeader[] = [
  { key: "title", label: "Judul & Pengumuman", sortable: true },
  { key: "status", label: "Status", sortable: true, align: "center", width: "w-32" },
  { key: "schedule", label: "Periode Tayang (WIB)", sortable: true, align: "center", width: "w-48" },
  { key: "updated_at", label: "Terakhir Diperbarui", sortable: true, align: "center", width: "w-36" },
  { key: "actions", label: "Aksi", align: "right", width: "w-36" },
];

const statusFilterOptions = [
  { value: "all", label: "Semua Status" },
  { value: "broadcasting", label: "Sedang Tayang" },
  { value: "ended", label: "Selesai Tayang" },
  { value: "upcoming", label: "Menunggu Jadwal" },
  { value: "draft", label: "Draf" },
  { value: "in_review", label: "Peninjauan" },
  { value: "approved", label: "Disetujui" },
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

const toInputDate = (value?: string | null): string => {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";

  const formatter = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Jakarta",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  const parts = formatter.formatToParts(date);
  const get = (type: string) => parts.find((p) => p.type === type)?.value || "";
  const year = get("year");
  const month = get("month");
  const day = get("day");
  let hour = get("hour");
  if (hour === "24") hour = "00";
  const minute = get("minute");
  return `${year}-${month}-${day}T${hour}:${minute}`;
};

const fromInputDate = (value: string): Date | null => {
  if (!value || !value.trim()) return null;
  const trimmed = value.trim();
  const withOffset = trimmed + (trimmed.length === 16 ? ":00+07:00" : "+07:00");
  const date = new Date(withOffset);
  if (Number.isNaN(date.getTime())) return null;
  return date;
};

export default function AnnouncementsAdminPage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">(() => {
    if (typeof window === "undefined") return "catalog";
    const params = new URLSearchParams(window.location.search);
    return params.get("create") === "true" || params.get("id") ? "workspace" : "catalog";
  });

  const now = useSyncExternalStore(emptySubscribe, () => Date.now(), () => 0);

  // Data State
  const [announcements, setAnnouncements] = useState<AnnouncementItem[]>([]);
  const [roles, setRoles] = useState<string[]>([]);
  const [selected, setSelected] = useState<AnnouncementItem | null>(null);

  // Draft state with lazy session storage initialization
  const [draft, setDraft] = useState<AnnouncementDraft>(() => {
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

  const [creating, setCreating] = useState(() => {
    if (typeof window === "undefined") return false;
    return new URLSearchParams(window.location.search).get("create") === "true";
  });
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
  const [targetTransition, setTargetTransition] = useState<AnnouncementItem["status"] | null>(null);

  const errorRef = useRef<HTMLDivElement>(null);

  // Permissions
  const canWrite = roles.some((role) =>
    ["Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Portal Administrator", "Reviewer"].includes(role)
  );

  const editable = canWrite && (!selected || selected.status !== "published" || canReview);

  // Load announcements list
  const loadData = useCallback(async () => {
    setLoading(true);
    const res = await getAdminAnnouncementsAction({page, pageSize});
    setLoading(false);

    if (res.success && res.data) {
      setAnnouncements(res.data);
      setServerTotal(res.pagination?.total ?? res.data.length);
      setPage(current => Math.min(current, Math.max(1, res.pagination?.total_pages ?? 1)));
      setRoles(res.roles || []);
    } else {
      setError(res.error || "Gagal memuat pengumuman platform");
    }
  }, [page, pageSize]);

  useAdminLiveData(loadData);

  useEffect(() => {
    let active = true;
    void getAdminAnnouncementsAction({page, pageSize}).then((res) => {
      if (!active) return;
      setLoading(false);
      if (res.success && res.data) {
        setAnnouncements(res.data);
        setServerTotal(res.pagination?.total ?? res.data.length);
      setPage(current => Math.min(current, Math.max(1, res.pagination?.total_pages ?? 1)));
        setRoles(res.roles || []);
      } else {
        setError(res.error || "Gagal memuat pengumuman platform");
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
    if (!idParam) return;

    let active = true;
    void getAdminAnnouncementDetailAction(idParam).then((res) => {
      if (!active) return;
      if (res.success && res.data) {
        const detail = res.data;
        setSelected(detail);
        setCreating(false);
        setDraft({
          title: detail.title || "",
          slug: detail.slug || "",
          body: detail.body || "",
          start_at: toInputDate(detail.start_at),
          end_at: toInputDate(detail.end_at),
          seo_title: detail.seo?.meta_title || detail.title || "",
          seo_description: detail.seo?.meta_description || "",
          indexable: detail.seo?.indexable ?? true,
        });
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
      return Boolean(draft.title.trim() || draft.body.trim());
    }
    if (selected) {
      return (
        draft.title !== (selected.title || "") ||
        draft.slug !== (selected.slug || "") ||
        draft.body !== (selected.body || "") ||
        draft.start_at !== toInputDate(selected.start_at) ||
        draft.end_at !== toInputDate(selected.end_at)
      );
    }
    return false;
  }, [activeTab, busy, creating, selected, draft]);

  const { confirmLeave } = useUnsavedChangesGuard({ isDirty });

  // Metrics Calculation
  const metrics = useMemo(() => {
    const total = announcements.length;
    const activeBroadcast = announcements.filter(
      (a) =>
        a.status === "published" &&
        (!a.start_at || (now > 0 && new Date(a.start_at).getTime() <= now)) &&
        (!a.end_at || (now > 0 && new Date(a.end_at).getTime() >= now))
    ).length;
    const ended = announcements.filter(
      (a) => a.status === "published" && Boolean(a.end_at && now > 0 && new Date(a.end_at).getTime() < now)
    ).length;
    const inReview = announcements.filter((a) => ["in_review", "approved"].includes(a.status)).length;
    const draftAndArchived = announcements.filter((a) => ["draft", "rejected", "archived"].includes(a.status)).length;
    return { total, activeBroadcast, ended, inReview, draftAndArchived };
  }, [announcements, now]);

  // Filter & Sort announcement items
  const filteredAnnouncements = useMemo(() => {
    const q = query.trim().toLowerCase();
    return announcements
      .filter((a) => {
        if (statusFilter !== "all") {
          if (statusFilter === "ended") {
            const isEnded = a.status === "published" && Boolean(a.end_at && now > 0 && new Date(a.end_at).getTime() < now);
            if (!isEnded) return false;
          } else if (statusFilter === "broadcasting") {
            const isBroadcasting =
              a.status === "published" &&
              (!a.start_at || (now > 0 && new Date(a.start_at).getTime() <= now)) &&
              (!a.end_at || (now > 0 && new Date(a.end_at).getTime() >= now));
            if (!isBroadcasting) return false;
          } else if (statusFilter === "upcoming") {
            const isUpcoming = a.status === "published" && Boolean(a.start_at && now > 0 && new Date(a.start_at).getTime() > now);
            if (!isUpcoming) return false;
          } else if (a.status !== statusFilter) {
            return false;
          }
        }
        if (!q) return true;
        return (
          a.title.toLowerCase().includes(q) ||
          a.slug.toLowerCase().includes(q) ||
          (a.body && a.body.toLowerCase().includes(q))
        );
      })
      .sort((a, b) => {
        const factor = sortDirection === "asc" ? 1 : -1;
        if (sortKey === "title") return a.title.localeCompare(b.title) * factor;
        if (sortKey === "status") return a.status.localeCompare(b.status) * factor;
        if (sortKey === "schedule") {
          const dateA = a.start_at ? new Date(a.start_at).getTime() : 0;
          const dateB = b.start_at ? new Date(b.start_at).getTime() : 0;
          return (dateA - dateB) * factor;
        }
        const dateA = a.updated_at ? new Date(a.updated_at).getTime() : 0;
        const dateB = b.updated_at ? new Date(b.updated_at).getTime() : 0;
        return (dateA - dateB) * factor;
      });
  }, [announcements, query, statusFilter, sortKey, sortDirection, now]);

  // Paginated slices
  const paginatedAnnouncements = useMemo(() => {
    return filteredAnnouncements;
  }, [filteredAnnouncements]);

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
  const setField = <K extends keyof AnnouncementDraft>(key: K, value: AnnouncementDraft[K]) => {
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
    setField("body", `${draft.body}\n${mediaMarkdown(selection)}\n`);
  };

  // Switch to creating mode
  const startCreate = () => {
    if (activeTab === "workspace" && !confirmLeave()) return;
    setSelected(null);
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

  // Switch to edit existing announcement
  const openEditor = async (item: AnnouncementItem) => {
    if (activeTab === "workspace" && !confirmLeave()) return;
    setSelected(item);
    setCreating(false);
    setError("");
    setNotice("");
    setBusy(true);

    try {
      const detailRes = await getAdminAnnouncementDetailAction(item.id);
      if (detailRes.success && detailRes.data) {
        const detail = detailRes.data;
        setSelected(detail);
        setDraft({
          title: detail.title || "",
          slug: detail.slug || "",
          body: detail.body || "",
          start_at: toInputDate(detail.start_at),
          end_at: toInputDate(detail.end_at),
          seo_title: detail.seo?.meta_title || detail.title || "",
          seo_description: detail.seo?.meta_description || "",
          indexable: detail.seo?.indexable ?? true,
        });
      } else {
        setDraft({
          title: item.title,
          slug: item.slug,
          body: item.body || "",
          start_at: toInputDate(item.start_at),
          end_at: toInputDate(item.end_at),
          seo_title: item.title,
          seo_description: "",
          indexable: true,
        });
      }
    } catch {
      setDraft({
        title: item.title,
        slug: item.slug,
        body: item.body || "",
        start_at: toInputDate(item.start_at),
        end_at: toInputDate(item.end_at),
        seo_title: item.title,
        seo_description: "",
        indexable: true,
      });
    } finally {
      setBusy(false);
      setActiveTab("workspace");
    }
  };

  // Save or Update handler
  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!draft.title.trim()) {
      setError("Judul pengumuman tidak boleh kosong.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }
    if (!draft.slug.trim()) {
      setError("Slug URL pengumuman tidak boleh kosong.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }

    setBusy(true);
    setError("");
    setNotice("");

    const parsedStartAt = fromInputDate(draft.start_at);
    const parsedEndAt = fromInputDate(draft.end_at);

    if (parsedStartAt && parsedEndAt && parsedStartAt.getTime() > parsedEndAt.getTime()) {
      setError("Waktu mulai penayangan tidak boleh lebih besar dari waktu selesai.");
      setBusy(false);
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }

    const seoPayload: SEOFormValue = {
      ...emptySEOValue(draft.slug.trim()),
      seo_title: draft.seo_title.trim() || draft.title.trim(),
      meta_description: draft.seo_description.trim(),
      indexable: draft.indexable ? "true" : "false",
    };

    const mediaUsages = mediaUsagesFromMarkdown(draft.body);

    try {
      if (selected && !creating) {
        const updateRes = await updateAnnouncementAction(selected.id, {
          title: draft.title.trim(),
          slug: draft.slug.trim(),
          body: draft.body,
          start_at: parsedStartAt,
          end_at: parsedEndAt,
          expected_version: selected.version || 1,
          seo: seoPayload,
          media_usages: mediaUsages,
        });

        if (!updateRes.success) {
          throw new Error(updateRes.error || "Gagal memperbarui pengumuman");
        }

        setNotice("Pengumuman berhasil diperbarui.");
        await loadData();
        setActiveTab("catalog");
      } else {
        const createRes = await createAnnouncementAction({
          title: draft.title.trim(),
          slug: draft.slug.trim(),
          body: draft.body,
          start_at: parsedStartAt,
          end_at: parsedEndAt,
          seo: seoPayload,
          media_usages: mediaUsages,
        });

        if (!createRes.success) {
          throw new Error(createRes.error || "Gagal membuat pengumuman");
        }

        

        try { sessionStorage.removeItem(STORAGE_KEY); } catch { /* Ignore unavailable session storage. */ }
        setNotice("Pengumuman draf baru berhasil disimpan.");
        await loadData();
        setActiveTab("catalog");
      }
    } catch (err: any) {
      const msg = err?.message || "Terjadi kesalahan saat menyimpan pengumuman.";
      setError(msg);
      setTimeout(() => {
        errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      }, 50);
    } finally {
      setBusy(false);
    }
  };

  // Execute transition
  const executeTransition = async (target: AnnouncementItem["status"]) => {
    if (!selected) return;
    setBusy(true);
    setError("");

    try {
      const res = await transitionAnnouncementAction(selected.id, target);
      if (!res.success) {
        throw new Error(res.error || "Gagal melakukan transisi status pengumuman");
      }

      setNotice(`Status pengumuman berhasil diubah menjadi ${statusLabels[target]}.`);
      setTransitionModalOpen(false);
      await loadData();
      setActiveTab("catalog");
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
      <ContentChangeRequestLink entityType="announcement" entityId={selected?.id} />
      {/* Top Header */}
      <div className="admin-page-header flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between border-b border-slate-200/70 dark:border-slate-800 pb-5">
        <div>
          <div className="flex items-center gap-2 text-xs font-semibold text-sky-700 dark:text-sky-400 uppercase tracking-wider mb-1">
            <AdminIcon name="announcement" className="h-4 w-4" />
            <span>Manajemen Informasi Resmi</span>
          </div>
          <h1 className="admin-page-title text-2xl font-black tracking-tight text-slate-900 dark:text-white">
            Pengumuman Platform
          </h1>
          <p className="admin-page-copy text-sm text-slate-600 dark:text-slate-400 mt-1">
            Atur siaran informasi mendesak, banner sistem, jadwal pemeliharaan, dan edaran administratif pembelajar.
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
                <span>Buat Pengumuman Baru</span>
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
            <AdminIcon name="announcement" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Total Pengumuman</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.total}</p>
          </div>
        </div>

        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-emerald-500">
          <div className="rounded-xl bg-emerald-50 dark:bg-emerald-950/60 p-2.5 text-emerald-600 dark:text-emerald-400">
            <AdminIcon name="check" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Sedang Tayang</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.activeBroadcast}</p>
          </div>
        </div>

        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-slate-400">
          <div className="rounded-xl bg-slate-100 dark:bg-slate-800 p-2.5 text-slate-500">
            <AdminIcon name="clock" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Selesai Tayang</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.ended}</p>
          </div>
        </div>

        <div className="admin-card p-4 flex items-center gap-3.5 border-l-4 border-l-yellow-500">
          <div className="rounded-xl bg-yellow-50 dark:bg-yellow-950/60 p-2.5 text-yellow-600 dark:text-yellow-400">
            <AdminIcon name="edit" className="h-5 w-5" />
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500 dark:text-slate-400">Draf &amp; Peninjauan</p>
            <p className="text-xl font-black text-slate-900 dark:text-white">{metrics.inReview + metrics.draftAndArchived}</p>
          </div>
        </div>
      </div>

      {/* Global Notice Alert */}
      {notice && (
        <div className="rounded-2xl border border-emerald-200 bg-emerald-50 p-4 text-xs font-medium text-emerald-800 dark:border-emerald-900 dark:bg-emerald-950/60 dark:text-emerald-300 flex items-center justify-between shadow-sm">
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

      {/* Global Error Alert */}
      {error && (
        <div
          ref={errorRef}
          id="form-error-alert"
          className="rounded-2xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800 dark:border-rose-900 dark:bg-rose-950/60 dark:text-rose-300 shadow-sm"
        >
          <div className="flex items-start justify-between gap-3">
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
          Direktori Pengumuman ({filteredAnnouncements.length})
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
            title="Direktori Pengumuman"
            description="Kelola seluruh edaran resmi, jadwal penyiaran, dan arsip pengumuman platform Teman Belajar."
            itemCount={filteredAnnouncements.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            searchPlaceholder="Cari judul, isi, atau slug..."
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
                ? "Memuat data pengumuman..."
                : query || statusFilter !== "all"
                ? "Tidak ada pengumuman yang cocok dengan filter."
                : "Belum ada pengumuman yang disusun. Mulai dengan membuat pengumuman baru."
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
            {paginatedAnnouncements.map((item) => (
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
                  </div>
                </td>

                <td className="px-4 py-3.5 align-middle text-center">
                  {(() => {
                    const display = getAnnouncementDisplayState(item, now);
                    return (
                      <span
                        className={`inline-block px-2.5 py-1 rounded-full text-[11px] font-bold uppercase tracking-wider ${display.badgeClass}`}
                      >
                        {display.label}
                      </span>
                    );
                  })()}
                </td>

                <td className="px-4 py-3.5 align-middle text-center text-xs text-slate-600 dark:text-slate-400 font-mono">
                  {item.start_at || item.end_at ? (
                    <div className="space-y-0.5">
                      <div>
                        <span>
                          {item.start_at
                            ? new Date(item.start_at).toLocaleDateString("id-ID", {
                                day: "numeric",
                                month: "short",
                                year: "numeric",
                              })
                            : "Segera"}
                        </span>
                        <span className="text-slate-400 mx-1">s/d</span>
                        <span
                          className={
                            item.end_at && now > 0 && new Date(item.end_at).getTime() < now
                              ? "text-slate-400 line-through"
                              : ""
                          }
                        >
                          {item.end_at
                            ? new Date(item.end_at).toLocaleDateString("id-ID", {
                                day: "numeric",
                                month: "short",
                                year: "numeric",
                              })
                            : "Seterusnya"}
                        </span>
                      </div>
                      {item.end_at && now > 0 && new Date(item.end_at).getTime() < now && (
                        <div className="text-[10px] text-slate-500 font-sans italic">
                          (Batas waktu terlampaui)
                        </div>
                      )}
                    </div>
                  ) : (
                    <span className="text-slate-400">Tanpa Batas Waktu</span>
                  )}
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
                      <button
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
                      <button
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
                      <button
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
                      <button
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
                  {selected ? "Mode Edit Pengumuman" : "Mode Buat Pengumuman"}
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
                {draft.title || (creating ? "Judul Pengumuman Belum Diisi" : "Pilih Pengumuman")}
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
              {/* Title & Slug Card */}
              <div className="admin-card p-5 space-y-4">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="edit" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Informasi Pengumuman
                </h3>

                <div className="space-y-1.5">
                  <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                    Judul Pengumuman <span className="text-rose-500">*</span>
                  </label>
                  <input
                    type="text"
                    required
                    value={draft.title}
                    disabled={!editable}
                    onChange={(e) => setField("title", e.target.value)}
                    placeholder="Contoh: Pemeliharaan Sistem &amp; Sinkronisasi Moodle LMS"
                    className="admin-input text-sm w-full font-bold"
                  />
                </div>

                <div className="space-y-1.5">
                  <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                    Slug URL Publik <span className="text-rose-500">*</span>
                  </label>
                  <div className="flex items-center rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 px-3 py-2">
                    <span className="text-xs text-slate-400 font-mono">/pengumuman/</span>
                    <input
                      type="text"
                      required
                      value={draft.slug}
                      disabled={!editable}
                      onChange={(e) => setField("slug", slugify(e.target.value))}
                      className="bg-transparent text-xs font-mono text-slate-800 dark:text-slate-200 focus:outline-none w-full ml-1"
                    />
                  </div>
                </div>

                {/* Scheduling Date Time Range */}
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100 dark:border-slate-800">
                  <div className="space-y-1.5">
                    <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                      Mulai Tayang (WIB)
                    </label>
                    <input
                      type="datetime-local"
                      value={draft.start_at}
                      disabled={!editable}
                      onChange={(e) => setField("start_at", e.target.value)}
                      className="admin-input text-xs w-full font-mono"
                    />
                    <p className="text-[10px] text-slate-400">Kosongkan jika ingin segera ditayangkan saat terbit.</p>
                  </div>

                  <div className="space-y-1.5">
                    <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                      Selesai Tayang (WIB)
                    </label>
                    <input
                      type="datetime-local"
                      value={draft.end_at}
                      disabled={!editable}
                      onChange={(e) => setField("end_at", e.target.value)}
                      className="admin-input text-xs w-full font-mono"
                    />
                    <p className="text-[10px] text-slate-400">Kosongkan jika tayang tanpa batas akhir.</p>
                  </div>
                </div>
              </div>

              {/* Markdown Content Editor */}
              <div className="admin-card p-5 space-y-3">
                <div className="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-slate-800">
                  <div>
                    <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                      <AdminIcon name="file" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                      Isi Lengkap Pengumuman (Markdown)
                    </h3>
                    <p className="text-xs text-slate-500 dark:text-slate-400">
                      Tulis rincian pesan, instruksi pengguna, atau prosedur teknis.
                    </p>
                  </div>
                </div>

                <CubaMarkdownEditor
                  id="announcement-markdown-editor"
                  label="Isi Lengkap Pengumuman"
                  value={draft.body}
                  onChange={(val) => setField("body", val)}
                  rows={16}
                  disabled={!editable}
                  placeholder="Tulis pesan pengumuman resmi di sini..."
                  mediaPickerSlot={
                    <MediaPicker
                      buttonLabel="Sisipkan Media"
                      onSelect={handleInsertMedia}
                    />
                  }
                />
              </div>
            </div>

            {/* Sidebar Meta & SEO Column */}
            <div className="space-y-6">
              {/* Publication Status Info */}
              <div className="admin-card p-5 space-y-4">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="clock" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Status &amp; Periode Siaran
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
              <div className="admin-card p-5 space-y-4">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="external" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Optimasi SEO &amp; Mesin Pencari
                </h3>

                <div className="space-y-3">
                  <div className="space-y-1">
                    <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                      Judul SEO (Meta Title)
                    </label>
                    <input
                      type="text"
                      value={draft.seo_title}
                      disabled={!editable}
                      onChange={(e) => setField("seo_title", e.target.value)}
                      placeholder="Judul untuk cuplikan mesin pencari..."
                      className="admin-input text-xs w-full"
                    />
                  </div>

                  <div className="space-y-1">
                    <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                      Deskripsi SEO (Meta Description)
                    </label>
                    <textarea
                      rows={3}
                      value={draft.seo_description}
                      disabled={!editable}
                      onChange={(e) => setField("seo_description", e.target.value)}
                      placeholder="Ringkasan penjelasan untuk mesin pencari..."
                      className="admin-input text-xs w-full"
                    />
                  </div>

                  <div className="pt-2">
                    <label className="flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
                      <input
                        type="checkbox"
                        checked={draft.indexable}
                        disabled={!editable}
                        onChange={(e) => setField("indexable", e.target.checked)}
                        className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                      />
                      Izinkan Google &amp; Mesin Pencari Mengindeks Pengumuman Ini
                    </label>
                  </div>
                </div>
              </div>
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
                      disabled={busy}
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
                      disabled={busy}
                      onClick={() => {
                        setTargetTransition("approved");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-sky-200 bg-sky-50 px-3 py-1.5 text-xs font-bold text-sky-800 hover:bg-sky-100 dark:border-sky-900 dark:bg-sky-950/60 dark:text-sky-300 transition"
                    >
                      Setujui Pengumuman
                    </button>
                  )}
                  {["approved", "in_review", "draft"].includes(selected.status) && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setTargetTransition("published");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-bold text-emerald-800 hover:bg-emerald-100 dark:border-emerald-900 dark:bg-emerald-950/60 dark:text-emerald-300 transition"
                    >
                      Terbitkan Pengumuman
                    </button>
                  )}
                  {selected.status === "published" && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setTargetTransition("archived");
                        setTransitionModalOpen(true);
                      }}
                      className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-800 dark:text-slate-300 transition"
                    >
                      Arsipkan Pengumuman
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
                    ? "Simpan Perubahan Pengumuman"
                    : "Simpan Draf Pengumuman"}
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
                  Anda akan mengubah status pengumuman{" "}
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
                  Tindakan ini akan mempengaruhi keterlihatan pengumuman pada portal publik Teman Belajar.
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
