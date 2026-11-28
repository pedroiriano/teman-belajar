"use client";

import { updatePageSelection } from "@/lib/admin-table-model";
import { useEffect, useMemo, useState, useSyncExternalStore, useTransition } from "react";
import { createPortal } from "react-dom";

const emptySubscribe = () => () => {};
import Link from "next/link";
import { useRouter } from "next/navigation";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable } from "@/components/admin-data-table";
import { AdminClientPagination } from "@/components/admin-pagination";
import { CubaSelect2 } from "@/components/cuba-select2";
import {
  transitionReviewItemAction,
} from "@/app/actions/review-queue";
import {
  type ReviewQueueItem,
  reviewModuleLabels,
  reviewModuleHrefs,
  reviewStatusLabels,
  reviewStatusBadgeClasses,
} from "@/types/review-queue";
import { CubaBulkActionBar } from "@/components/bulk-actions/cuba-bulk-action-bar";
import { CubaBulkConfirmModal } from "@/components/bulk-actions/cuba-bulk-confirm-modal";
import { executeBulkActionAction } from "@/app/actions/bulk-actions";
import type {
  BulkActionType,
  BulkSelectedItem,
  BulkOperationProgress,
  BulkOperationResult,
} from "@/types/bulk-actions";
import { getReviewNotesAction, type ReviewNote } from "@/app/actions/review-notes";
import { CubaReviewNotesCard } from "@/components/review-notes/cuba-review-notes-card";
import {
  EDITORIAL_SLA_HOURS,
  evaluateEditorialSLA,
  summarizeEditorialSLA,
} from "@/lib/editorial-sla";

interface CubaReviewQueueProps {
  initialItems: ReviewQueueItem[];
  roles: string[];
}

interface ConfirmationModalState {
  item: ReviewQueueItem;
  targetStatus: string;
  notes: string;
}

export function CubaReviewQueue({ initialItems, roles }: CubaReviewQueueProps) {
  const [items, setItems] = useState<ReviewQueueItem[]>(initialItems);
  const [searchQuery, setSearchQuery] = useState("");
  const [moduleFilter, setModuleFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("in_review");
  const [sortKey, setSortKey] = useState<"updated_at" | "title" | "module" | "status">("updated_at");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [confirmModal, setConfirmModal] = useState<ConfirmationModalState | null>(null);
  const [confirmModalNotes, setConfirmModalNotes] = useState<ReviewNote[]>([]);
  const [viewNotesItem, setViewNotesItem] = useState<ReviewQueueItem | null>(null);
  const [notesForItem, setNotesForItem] = useState<ReviewNote[]>([]);
  const [isLoadingNotes, setIsLoadingNotes] = useState(false);
  const [isPending, startTransition] = useTransition();
  const router = useRouter();
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  useEffect(() => {
    if (confirmModal || isPending) return;
    const frame = requestAnimationFrame(() => setItems(initialItems));
    return () => cancelAnimationFrame(frame);
  }, [initialItems, confirmModal, isPending]);

  useEffect(() => {
    if (!confirmModal && !viewNotesItem) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        if (confirmModal && !isPending) {
          e.preventDefault();
          setConfirmModal(null);
        } else if (viewNotesItem) {
          e.preventDefault();
          setViewNotesItem(null);
        }
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [confirmModal, viewNotesItem, isPending]);

  // Multi-item selection state
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [bulkAction, setBulkAction] = useState<BulkActionType | null>(null);
  const [isBulkModalOpen, setIsBulkModalOpen] = useState(false);
  const [isBulkProcessing, setIsBulkProcessing] = useState(false);
  const [bulkProgress, setBulkProgress] = useState<BulkOperationProgress | null>(null);
  const [bulkResult, setBulkResult] = useState<BulkOperationResult | null>(null);

  const canReview = roles.some((r) =>
    ["Portal Administrator", "Reviewer"].includes(r)
  );
  const canWrite = roles.some((r) =>
    ["Portal Administrator", "Content Editor"].includes(r)
  );


  // KPI Counters
  const kpi = useMemo(() => {
    let pending_review = 0;
    let approved = 0;
    let needs_revision = 0;
    for (const item of items) {
      if (item.status === "in_review") pending_review++;
      else if (item.status === "approved") approved++;
      else if (item.status === "draft") needs_revision++;
    }
    return {
      pending_review,
      approved,
      needs_revision,
      total: items.length,
    };
  }, [items]);

  // Filtering
  const editorialSLA = useMemo(() => summarizeEditorialSLA(items), [items]);
  const filteredItems = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return items.filter((item) => {
      const matchStatus =
        statusFilter === "all" || item.status.toLowerCase() === statusFilter.toLowerCase();
      if (!matchStatus) return false;

      const matchModule =
        moduleFilter === "all" || item.module.toLowerCase() === moduleFilter.toLowerCase();
      if (!matchModule) return false;

      if (!q) return true;
      const modLabel = reviewModuleLabels[item.module] || item.module;
      const statLabel = reviewStatusLabels[item.status] || item.status;
      return (
        item.title.toLowerCase().includes(q) ||
        item.author.toLowerCase().includes(q) ||
        modLabel.toLowerCase().includes(q) ||
        statLabel.toLowerCase().includes(q) ||
        item.id.toLowerCase().includes(q)
      );
    });
  }, [items, searchQuery, statusFilter, moduleFilter]);

  // Sorting
  const sortedItems = useMemo(() => {
    return [...filteredItems].sort((a, b) => {
      let first: string | number = a[sortKey] || "";
      let second: string | number = b[sortKey] || "";

      if (sortKey === "updated_at") {
        first = new Date(a.updated_at).getTime();
        second = new Date(b.updated_at).getTime();
      }

      if (first < second) return sortDirection === "asc" ? -1 : 1;
      if (first > second) return sortDirection === "asc" ? 1 : -1;
      return 0;
    });
  }, [filteredItems, sortKey, sortDirection]);

  // Pagination
  const totalPages = Math.max(1, Math.ceil(sortedItems.length / pageSize));
  const currentPage = Math.min(page, totalPages);
  const paginatedItems = useMemo(() => {
    const start = (currentPage - 1) * pageSize;
    return sortedItems.slice(start, start + pageSize);
  }, [sortedItems, currentPage, pageSize]);

  const handleSort = (key: "updated_at" | "title" | "module" | "status") => {
    if (sortKey === key) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("asc");
    }
  };

  const openConfirmModal = (item: ReviewQueueItem, targetStatus: string) => {
    setError("");
    setNotice("");
    setConfirmModalNotes([]);
    setConfirmModal({
      item,
      targetStatus,
      notes: "",
    });
    getReviewNotesAction(item.module, item.id).then((res) => {
      if (res.success && res.data) {
        setConfirmModalNotes(res.data);
      }
    });
  };

  const handleOpenNotes = async (item: ReviewQueueItem) => {
    setViewNotesItem(item);
    setIsLoadingNotes(true);
    const res = await getReviewNotesAction(item.module, item.id);
    if (res.success && res.data) {
      setNotesForItem(res.data);
    } else {
      setNotesForItem([]);
    }
    setIsLoadingNotes(false);
  };

  const executeTransition = () => {
    if (!confirmModal) return;
    const { item, targetStatus, notes } = confirmModal;

    if (targetStatus === "draft" && !notes.trim()) {
      setError("Wajib menyertakan catatan peninjau saat mengembalikan konten ke draf.");
      return;
    }

    startTransition(async () => {
      setError("");
      const result = await transitionReviewItemAction({
        id: item.id,
        module: item.module,
        targetStatus,
        reviewerNotes: notes.trim() || undefined,
      });

      if (!result.success) {
        setError(result.error || "Gagal memperbarui status alur kerja.");
        return;
      }

      // Update local item status
      setItems((prev) =>
        prev.map((it) =>
          it.id === item.id && it.module === item.module
            ? { ...it, status: targetStatus, updated_at: new Date().toISOString() }
            : it
        )
      );

      const targetLabel = reviewStatusLabels[targetStatus] || targetStatus;
      setNotice(
        `Berhasil: Konten "${item.title}" dipindahkan ke status ${targetLabel}.`
      );
      setConfirmModal(null);
      router.refresh();
    });
  };

  const handleToggleSelectAll = (checked: boolean, visibleIds?: string[]) => {
    const ids = visibleIds ?? paginatedItems.map(item => item.id);
    setSelectedIds(previous => updatePageSelection(previous, ids, checked));
  };

  const handleToggleRow = (id: string) => {
    const next = new Set(selectedIds);
    if (next.has(id)) {
      next.delete(id);
    } else {
      next.add(id);
    }
    setSelectedIds(next);
  };

  const handleOpenBulkAction = (action: BulkActionType) => {
    setBulkAction(action);
    setBulkResult(null);
    setBulkProgress(null);
    setIsBulkModalOpen(true);
  };

  const handleCloseBulkModal = () => {
    if (isBulkProcessing) return;
    setIsBulkModalOpen(false);
    setBulkAction(null);
    if (bulkResult && bulkResult.failed === 0) {
      setSelectedIds(new Set());
    }
    setBulkResult(null);
    setBulkProgress(null);
  };

  const selectedReviewItems: BulkSelectedItem[] = useMemo(() => {
    return items
      .filter((it) => selectedIds.has(it.id))
      .map((it) => ({
        id: it.id,
        title: it.title,
        currentStatus: reviewStatusLabels[it.status] || it.status,
        module: "review-queue",
      }));
  }, [items, selectedIds]);

  const handleConfirmBulk = async () => {
    if (!bulkAction || selectedReviewItems.length === 0) return;

    setIsBulkProcessing(true);
    const total = selectedReviewItems.length;
    setBulkProgress({
      total,
      current: 1,
      currentTitle: selectedReviewItems[0]?.title || "",
      percent: 15,
    });

    try {
      const stepInterval = setInterval(() => {
        setBulkProgress((prev) => {
          if (!prev) return null;
          const nextCurrent = Math.min(prev.current + 1, prev.total);
          return {
            total: prev.total,
            current: nextCurrent,
            currentTitle: selectedReviewItems[nextCurrent - 1]?.title || prev.currentTitle,
            percent: Math.min(Math.round((nextCurrent / prev.total) * 85), 85),
          };
        });
      }, 250);

      const res = await executeBulkActionAction("review-queue", bulkAction, selectedReviewItems);

      clearInterval(stepInterval);
      setBulkProgress({
        total,
        current: total,
        currentTitle: "Selesai",
        percent: 100,
      });

      setBulkResult(res);

      if (res.succeeded > 0) {
        const targetStatus = bulkAction === "approve" ? "approved" : bulkAction === "publish" ? "published" : "draft";
        setItems((prev) =>
          prev.map((it) =>
            selectedIds.has(it.id)
              ? { ...it, status: targetStatus as any, updated_at: new Date().toISOString() }
              : it
          )
        );
        setNotice(`${res.succeeded} konten berhasil diperbarui secara massal.`);
        startTransition(() => {
          router.refresh();
        });
      }
    } catch (err: any) {
      setBulkResult({
        total,
        succeeded: 0,
        failed: total,
        errors: [{ id: "err", title: "Sistem", error: err.message || "Gagal mengeksekusi operasi massal" }],
      });
    } finally {
      setIsBulkProcessing(false);
    }
  };

  return (

    <div className="space-y-6">
      {/* 4 Cuba KPI Cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {/* KPI 1: Menunggu Peninjauan */}
        <article
          onClick={() => { setStatusFilter("in_review"); setPage(1); }}
          className={`admin-card cursor-pointer p-5 transition-all hover:scale-[1.02] ${
            statusFilter === "in_review"
              ? "ring-2 ring-yellow-400 dark:ring-yellow-500 shadow-md"
              : ""
          }`}
        >
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Menunggu Peninjauan
              </p>
              <p className="mt-2 text-3xl font-black text-slate-900 dark:text-white">
                {kpi.pending_review}
              </p>
            </div>
            <span className="flex h-12 w-12 items-center justify-center rounded-2xl bg-yellow-50 text-yellow-600 dark:bg-yellow-950/40 dark:text-yellow-400 shadow-sm">
              <AdminIcon name="clock" className="h-6 w-6" />
            </span>
          </div>
          <p className="mt-3 text-xs text-slate-500 dark:text-slate-400">
            Perlu evaluasi kelayakan terbit
          </p>
        </article>

        {/* KPI 2: Siap Terbit (Disetujui) */}
        <article
          onClick={() => { setStatusFilter("approved"); setPage(1); }}
          className={`admin-card cursor-pointer p-5 transition-all hover:scale-[1.02] ${
            statusFilter === "approved"
              ? "ring-2 ring-sky-400 dark:ring-sky-500 shadow-md"
              : ""
          }`}
        >
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Siap Terbit (Disetujui)
              </p>
              <p className="mt-2 text-3xl font-black text-slate-900 dark:text-white">
                {kpi.approved}
              </p>
            </div>
            <span className="flex h-12 w-12 items-center justify-center rounded-2xl bg-sky-50 text-sky-600 dark:bg-sky-950/40 dark:text-sky-400 shadow-sm">
              <AdminIcon name="check" className="h-6 w-6" />
            </span>
          </div>
          <p className="mt-3 text-xs text-slate-500 dark:text-slate-400">
            Disetujui & siap rilis ke publik
          </p>
        </article>

        {/* KPI 3: Perlu Revisi (Draf) */}
        <article
          onClick={() => { setStatusFilter("draft"); setPage(1); }}
          className={`admin-card cursor-pointer p-5 transition-all hover:scale-[1.02] ${
            statusFilter === "draft"
              ? "ring-2 ring-slate-400 dark:ring-slate-500 shadow-md"
              : ""
          }`}
        >
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Perlu Revisi (Draf)
              </p>
              <p className="mt-2 text-3xl font-black text-slate-900 dark:text-white">
                {kpi.needs_revision}
              </p>
            </div>
            <span className="flex h-12 w-12 items-center justify-center rounded-2xl bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300 shadow-sm">
              <AdminIcon name="edit" className="h-6 w-6" />
            </span>
          </div>
          <p className="mt-3 text-xs text-slate-500 dark:text-slate-400">
            Dikembalikan ke editor konten
          </p>
        </article>

        {/* KPI 4: Total Item Terdaftar */}
        <article
          onClick={() => { setStatusFilter("all"); setPage(1); }}
          className={`admin-card cursor-pointer p-5 transition-all hover:scale-[1.02] ${
            statusFilter === "all"
              ? "ring-2 ring-blue-400 dark:ring-blue-500 shadow-md"
              : ""
          }`}
        >
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                Total Item Antrean
              </p>
              <p className="mt-2 text-3xl font-black text-slate-900 dark:text-white">
                {kpi.total}
              </p>
            </div>
            <span className="flex h-12 w-12 items-center justify-center rounded-2xl bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300 shadow-sm">
              <AdminIcon name="audit" className="h-6 w-6" />
            </span>
          </div>
          <p className="mt-3 text-xs text-slate-500 dark:text-slate-400">
            Lintas 7 modul editorial terpadu
          </p>
        </article>
      </div>

      {/* Work Inbox (Action-First) Quick Focus Bar & Editorial SLA 48 Jam */}
      <div className="admin-card p-4 space-y-3 border-sky-200/80 dark:border-sky-900/60">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <p className="text-[11px] font-extrabold uppercase tracking-wider text-sky-600 dark:text-sky-400">
              Work Inbox Â· Action-First &amp; SLA Editorial ({EDITORIAL_SLA_HOURS} Jam / 2Ã—24 Jam)
            </p>
            <p className="text-xs text-slate-600 dark:text-slate-300">
              Fokus langsung pada item yang membutuhkan keputusan Anda hari ini sebelum melewati batas SLA peninjauan.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2" role="tablist" aria-label="Filter cepat Work Inbox">
            {[
              { key: "in_review", label: "Perlu Ditinjau", count: kpi.pending_review },
              { key: "approved", label: "Siap Terbit", count: kpi.approved },
              { key: "draft", label: "Perlu Revisi", count: kpi.needs_revision },
              { key: "all", label: "Semua Antrean", count: kpi.total },
            ].map((tab) => {
              const active = statusFilter === tab.key;
              return (
                <button
                  key={tab.key}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => {
                    setStatusFilter(tab.key);
                    setPage(1);
                  }}
                  className={`inline-flex items-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-bold transition ${
                    active
                      ? "border-sky-500 bg-sky-600 text-white shadow-sm"
                      : "border-slate-200 bg-white text-slate-700 hover:border-sky-300 hover:bg-sky-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:border-sky-600"
                  }`}
                >
                  <span>{tab.label}</span>
                  <span
                    className={`rounded-full px-1.5 py-0.5 text-[10px] font-extrabold ${
                      active
                        ? "bg-white/20 text-white"
                        : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    }`}
                  >
                    {tab.count}
                  </span>
                </button>
              );
            })}
          </div>
        </div>

        <div className="grid grid-cols-2 gap-2.5 border-t border-slate-100 pt-3 dark:border-slate-800 sm:grid-cols-4">
          <div className="rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 dark:border-slate-800 dark:bg-slate-900/60">
            <p className="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
              Kepatuhan SLA 48j
            </p>
            <p className="mt-0.5 text-base font-black text-sky-700 dark:text-sky-300">
              {editorialSLA.compliancePercent}%
            </p>
          </div>
          <div className="rounded-xl border border-emerald-200/80 bg-emerald-50/60 px-3 py-2 dark:border-emerald-900/50 dark:bg-emerald-950/20">
            <p className="text-[10px] font-bold uppercase tracking-wider text-emerald-700 dark:text-emerald-300">
              Tepat Waktu (â‰¤36j)
            </p>
            <p className="mt-0.5 text-base font-black text-emerald-800 dark:text-emerald-200">
              {editorialSLA.onTrackCount}
            </p>
          </div>
          <div className="rounded-xl border border-yellow-200/80 bg-yellow-50/60 px-3 py-2 dark:border-yellow-900/50 dark:bg-yellow-950/20">
            <p className="text-[10px] font-bold uppercase tracking-wider text-yellow-800 dark:text-yellow-200">
              Mendekati Batas (36â€“48j)
            </p>
            <p className="mt-0.5 text-base font-black text-yellow-900 dark:text-yellow-100">
              {editorialSLA.atRiskCount}
            </p>
          </div>
          <div className="rounded-xl border border-rose-200/80 bg-rose-50/60 px-3 py-2 dark:border-rose-900/50 dark:bg-rose-950/20">
            <p className="text-[10px] font-bold uppercase tracking-wider text-rose-700 dark:text-rose-300">
              Melewati SLA (&gt;48j)
            </p>
            <p className="mt-0.5 text-base font-black text-rose-800 dark:text-rose-200">
              {editorialSLA.breachedCount}
            </p>
          </div>
        </div>
      </div>

      {/* Notifications / Feedback Alerts */}
      {notice && (
        <div
          role="status"
          className="admin-alert-success flex items-center justify-between gap-3"
        >
          <span className="flex items-center gap-2">
            <AdminIcon name="check" className="h-5 w-5 shrink-0 text-emerald-600" />
            <span>{notice}</span>
          </span>
          <button
            type="button"
            onClick={() => setNotice("")}
            className="text-xs font-bold text-emerald-700 hover:underline"
          >
            Tutup
          </button>
        </div>
      )}

      {error && (
        <div
          role="alert"
          className="admin-alert-error flex items-center justify-between gap-3"
        >
          <span className="flex items-center gap-2">
            <AdminIcon name="alert" className="h-5 w-5 shrink-0 text-rose-600" />
            <span>{error}</span>
          </span>
          <button
            type="button"
            onClick={() => setError("")}
            className="text-xs font-bold text-rose-700 hover:underline"
          >
            Tutup
          </button>
        </div>
      )}

      {/* Filter & Search Toolbar */}
      <section className="admin-card p-5 space-y-4">
        {/* Status Filter Tabs */}
        <div className="flex flex-wrap items-center gap-2 border-b border-slate-200/80 dark:border-slate-800 pb-3">
          <span className="text-xs font-bold text-slate-500 dark:text-slate-400 mr-2">
            Status:
          </span>
          <button
            type="button"
            onClick={() => { setStatusFilter("in_review"); setPage(1); }}
            className={`inline-flex items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-bold transition-all ${
              statusFilter === "in_review"
                ? "bg-yellow-400/20 text-yellow-800 border border-yellow-400/40 dark:bg-yellow-950/50 dark:text-yellow-300 dark:border-yellow-700"
                : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200"
            }`}
          >
            Menunggu Peninjauan
            <span className="cuba-badge cuba-badge-warning text-[10px] py-0 px-1.5">
              {kpi.pending_review}
            </span>
          </button>

          <button
            type="button"
            onClick={() => { setStatusFilter("approved"); setPage(1); }}
            className={`inline-flex items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-bold transition-all ${
              statusFilter === "approved"
                ? "bg-sky-500/20 text-sky-800 border border-sky-400/40 dark:bg-sky-950/50 dark:text-sky-300 dark:border-sky-700"
                : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200"
            }`}
          >
            Siap Terbit
            <span className="cuba-badge cuba-badge-primary text-[10px] py-0 px-1.5">
              {kpi.approved}
            </span>
          </button>

          <button
            type="button"
            onClick={() => { setStatusFilter("draft"); setPage(1); }}
            className={`inline-flex items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-bold transition-all ${
              statusFilter === "draft"
                ? "bg-slate-300/40 text-slate-800 border border-slate-400 dark:bg-slate-800 dark:text-slate-200"
                : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200"
            }`}
          >
            Perlu Revisi (Draf)
            <span className="cuba-badge cuba-badge-neutral text-[10px] py-0 px-1.5">
              {kpi.needs_revision}
            </span>
          </button>

          <button
            type="button"
            onClick={() => { setStatusFilter("all"); setPage(1); }}
            className={`inline-flex items-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-bold transition-all ${
              statusFilter === "all"
                ? "bg-blue-600 text-white shadow-sm"
                : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200"
            }`}
          >
            Semua
            <span className="opacity-80 text-[10px]">({kpi.total})</span>
          </button>
        </div>

        {/* Search & Module Dropdown Controls */}
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_240px]">
          <div className="relative">
            <span className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-slate-400">
              <AdminIcon name="search" className="h-4 w-4" />
            </span>
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => { setSearchQuery(e.target.value); setPage(1); }}
              placeholder="Cari judul, penulis, modul, atau IDâ€¦"
              className="admin-input pl-9"
              aria-label="Cari antrean peninjauan"
            />
          </div>

          <div>
            <CubaSelect2
              id="review-queue-module-filter"
              value={moduleFilter}
              onChange={(val) => {
                setModuleFilter(val);
                setPage(1);
              }}
              options={[
                { value: "all", label: "Semua Modul Konten" },
                ...Object.entries(reviewModuleLabels).map(([key, label]) => ({
                  value: key,
                  label,
                })),
              ]}
              placeholder="Filter modul"
              clearable={false}
            />
          </div>
        </div>
      </section>

      {/* Cuba DataTable */}
      <AdminDataTable
        title="Daftar Antrean Peninjauan"
        description={`${sortedItems.length} konten memenuhi filter saat ini`}
        itemCount={sortedItems.length}
        headers={[
          { label: "Modul", key: "module", sortable: true },
          { label: "Judul Konten & Penulis", key: "title", sortable: true },
          { label: "Status", key: "status", sortable: true },
          { label: "Terakhir Diperbarui", key: "updated_at", sortable: true },
          { label: "Aksi Peninjau" },
        ]}
        sortKey={sortKey}
        sortDirection={sortDirection}
        onSortChange={(key: string) => handleSort(key as "updated_at" | "title" | "module" | "status")}
        emptyState="Tidak ada konten pada antrean peninjauan untuk kriteria filter ini."
        selectable={true}
        isAllSelected={paginatedItems.length > 0 && paginatedItems.every((it) => selectedIds.has(it.id))}
        isSomeSelected={paginatedItems.some((it) => selectedIds.has(it.id)) && !paginatedItems.every((it) => selectedIds.has(it.id))}
        onToggleSelectAll={handleToggleSelectAll}
        bulkActionBar={
          <CubaBulkActionBar
            selectedCount={selectedIds.size}
            totalCount={sortedItems.length}
            onActionClick={handleOpenBulkAction}
            onClearSelection={() => setSelectedIds(new Set())}
            disabled={isBulkProcessing}
            allowedActions={["approve", "publish", "delete"]}
          />
        }
      >
        {paginatedItems.map((item) => {
          const modLabel = reviewModuleLabels[item.module] || item.module;
          const statLabel = reviewStatusLabels[item.status] || item.status;
          const badgeClass = reviewStatusBadgeClasses[item.status] || "cuba-badge-neutral";
          const editorHref = reviewModuleHrefs[item.module]
            ? reviewModuleHrefs[item.module](item.id)
            : `/dashboard/${item.module}`;
          const isChecked = selectedIds.has(item.id);

          return (
            <tr
              key={`${item.module}-${item.id}`}
              className={`hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors ${
                isChecked ? "bg-sky-50/40 dark:bg-sky-950/20" : ""
              }`}
            >
              {/* Kolom Checkbox */}
              <td className="w-10 px-4 py-3 text-center">
                <input
                  type="checkbox"
                  className="cuba-checkbox h-4 w-4 rounded border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-sky-600 focus:ring-sky-500 cursor-pointer"
                  checked={isChecked}
                  onChange={() => handleToggleRow(item.id)}
                  aria-label={`Pilih ${item.title}`}
                />
              </td>

              {/* Kolom Modul */}
              <td className="p-4" data-label="Modul">
                <span className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/80 px-2.5 py-1 text-xs font-black text-slate-700 dark:text-slate-200">
                  <AdminIcon name="file" className="h-3.5 w-3.5 text-sky-600" />
                  {modLabel}
                </span>
              </td>

              {/* Kolom Judul & Penulis */}
              <td className="p-4" data-label="Judul Konten & Penulis">
                <div className="max-w-md">
                  <Link
                    href={editorHref}
                    className="font-bold text-slate-900 dark:text-white hover:text-sky-600 dark:hover:text-sky-400 line-clamp-1 transition-colors"
                    title={item.title}
                  >
                    {item.title}
                  </Link>
                  <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                    Oleh: <span className="font-semibold text-slate-700 dark:text-slate-300">{item.author || "Anonim"}</span> Â· ID: <span className="font-mono text-[11px] opacity-75">{item.id.slice(0, 8)}â€¦</span>
                  </p>
                </div>
              </td>

              {/* Kolom Status */}
              <td className="p-4" data-label="Status">
                <div className="flex flex-col items-start gap-1">
                  <span className={`cuba-badge ${badgeClass}`}>
                    {statLabel}
                  </span>
                  {item.status === "in_review" && (() => {
                    const sla = evaluateEditorialSLA(item.updated_at, item.status);
                    return (
                      <span
                        className={`inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-extrabold ${sla.badgeClass}`}
                        title={`Target SLA Peninjauan: ${EDITORIAL_SLA_HOURS} jam (2Ã—24 jam)`}
                      >
                        {sla.label}
                      </span>
                    );
                  })()}
                </div>
              </td>

              {/* Kolom Terakhir Diperbarui */}
              <td className="p-4 text-xs text-slate-600 dark:text-slate-400" data-label="Terakhir Diperbarui">
                <div className="flex items-center gap-1.5">
                  <AdminIcon name="clock" className="h-3.5 w-3.5 text-slate-400" />
                  <time dateTime={item.updated_at}>
                    {item.updated_at
                      ? new Date(item.updated_at).toLocaleDateString("id-ID", {
                          day: "numeric",
                          month: "short",
                          year: "numeric",
                          hour: "2-digit",
                          minute: "2-digit",
                        })
                      : "-"}
                  </time>
                </div>
              </td>

              {/* Kolom Aksi Peninjau */}
              <td className="p-4" data-label="Aksi Peninjau">
                <div className="flex flex-wrap items-center gap-2">
                  {/* Aksi cepat untuk status in_review */}
                  {canReview && item.status === "in_review" && (
                    <>
                      <button
                        type="button"
                        onClick={() => openConfirmModal(item, "approved")}
                        className="admin-button !min-h-8 !px-2.5 !py-1 text-xs"
                        title="Setujui konten ini agar siap dipublikasikan"
                      >
                        <AdminIcon name="check" className="h-3.5 w-3.5" />
                        Setujui
                      </button>

                      <button
                        type="button"
                        onClick={() => openConfirmModal(item, "draft")}
                        className="admin-button-secondary !min-h-8 !px-2.5 !py-1 text-xs !text-rose-600 hover:!bg-rose-50 dark:hover:!bg-rose-950/40 border-rose-200"
                        title="Kembalikan konten ini ke draf untuk diperbaiki"
                      >
                        <AdminIcon name="x" className="h-3.5 w-3.5" />
                        Kembalikan
                      </button>
                    </>
                  )}

                  {/* Aksi cepat untuk status approved */}
                  {canReview && item.status === "approved" && (
                    <>
                      <button
                        type="button"
                        onClick={() => openConfirmModal(item, "published")}
                        className="admin-button !min-h-8 !px-2.5 !py-1 text-xs !bg-emerald-600 hover:!bg-emerald-700"
                        title="Terbitkan konten ini ke portal publik"
                      >
                        <AdminIcon name="check" className="h-3.5 w-3.5" />
                        Terbitkan
                      </button>

                      <button
                        type="button"
                        onClick={() => openConfirmModal(item, "draft")}
                        className="admin-button-secondary !min-h-8 !px-2.5 !py-1 text-xs !text-rose-600 hover:!bg-rose-50 border-rose-200"
                        title="Batalkan persetujuan dan kembalikan ke draf"
                      >
                        <AdminIcon name="x" className="h-3.5 w-3.5" />
                        Ke Draf
                      </button>
                    </>
                  )}

                  {/* Aksi cepat untuk status draft (jika editor ingin mengajukan ulang) */}
                  {canWrite && item.status === "draft" && (
                    <button
                      type="button"
                      onClick={() => openConfirmModal(item, "in_review")}
                      className="admin-button-secondary !min-h-8 !px-2.5 !py-1 text-xs"
                      title="Ajukan konten ini untuk ditinjau ulang"
                    >
                      <AdminIcon name="arrow" className="h-3.5 w-3.5" />
                      Ajukan Review
                    </button>
                  )}

                  {/* Tombol Riwayat Catatan Editorial */}
                  <button
                    type="button"
                    onClick={() => handleOpenNotes(item)}
                    className="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-2.5 py-1 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
                    title="Lihat riwayat catatan & diskusi editorial"
                  >
                    <AdminIcon name="message" className="h-3.5 w-3.5 text-sky-600" />
                    <span>Catatan</span>
                  </button>

                  {/* Link ke editor lengkap */}
                  <Link
                    href={editorHref}
                    className="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-2.5 py-1 text-xs font-bold text-sky-700 dark:text-sky-400 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
                    title="Buka editor lengkap"
                  >
                    <AdminIcon name="external" className="h-3.5 w-3.5" />
                    Buka Editor
                  </Link>
                </div>
              </td>
            </tr>
          );
        })}
      </AdminDataTable>

      {/* Pagination */}
      <AdminClientPagination
        page={currentPage}
        pages={totalPages}
        total={sortedItems.length}
        pageSize={pageSize}
        onPageChange={setPage}
        onPageSizeChange={(size) => { setPageSize(size); setPage(1); }}
      />

      {/* Cuba Workflow Confirmation Modal */}
      {confirmModal && mounted && createPortal(
        <div
          role="dialog"
          aria-modal="true"
          className="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
          onClick={(e) => {
            if (!isPending && e.target === e.currentTarget) setConfirmModal(null);
          }}
          onMouseDown={(e) => {
            if (!isPending && e.target === e.currentTarget) setConfirmModal(null);
          }}
        >
          <div
            className="w-full max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
            onClick={(e) => e.stopPropagation()}
            onMouseDown={(e) => e.stopPropagation()}
          >
            {/* Header Dialog */}
            <div className="border-b border-slate-100 dark:border-slate-800 p-5 flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div
                  className={`flex h-10 w-10 items-center justify-center rounded-xl font-bold text-white shadow-sm ${
                    confirmModal.targetStatus === "approved"
                      ? "bg-sky-600"
                      : confirmModal.targetStatus === "published"
                      ? "bg-emerald-600"
                      : "bg-rose-600"
                  }`}
                >
                  <AdminIcon
                    name={
                      confirmModal.targetStatus === "approved"
                        ? "check"
                        : confirmModal.targetStatus === "published"
                        ? "check"
                        : "edit"
                    }
                    className="h-5 w-5"
                  />
                </div>
                <div>
                  <h3 className="text-base font-extrabold text-slate-900 dark:text-white tracking-tight">
                    {confirmModal.targetStatus === "approved"
                      ? "Setujui Konten Editorial"
                      : confirmModal.targetStatus === "published"
                      ? "Terbitkan Konten ke Publik"
                      : "Kembalikan Konten ke Draf"}
                  </h3>
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    Modul {reviewModuleLabels[confirmModal.item.module]} Â· ID: {confirmModal.item.id.slice(0, 8)}
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => setConfirmModal(null)}
                className="rounded-lg p-1 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                aria-label="Tutup dialog"
              >
                <AdminIcon name="x" className="h-5 w-5" />
              </button>
            </div>

            {/* Konten & Catatan Peninjau */}
            <div className="p-5 space-y-4">
              <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-800/40 p-3.5">
                <p className="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
                  Konten Yang Dievaluasi
                </p>
                <h4 className="mt-1 text-sm font-extrabold text-slate-900 dark:text-white line-clamp-2">
                  {confirmModal.item.title}
                </h4>
                <div className="mt-2 flex flex-wrap items-center gap-3 text-xs text-slate-500 dark:text-slate-400">
                  <span>Penulis: <strong className="text-slate-700 dark:text-slate-300">{confirmModal.item.author}</strong></span>
                  <span>Â·</span>
                  <span>Status Saat Ini: <strong className="text-slate-700 dark:text-slate-300">{reviewStatusLabels[confirmModal.item.status]}</strong></span>
                </div>
              </div>

              {/* Past Review Notes Thread in Confirmation Modal */}
              {confirmModalNotes.length > 0 && (
                <div className="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-3.5 space-y-2">
                  <div className="flex items-center justify-between text-xs font-bold text-slate-700 dark:text-slate-300">
                    <span className="flex items-center gap-1.5">
                      <AdminIcon name="message" className="h-3.5 w-3.5 text-sky-600" />
                      Riwayat Catatan Sebelumnya ({confirmModalNotes.length})
                    </span>
                  </div>
                  <div className="max-h-36 overflow-y-auto space-y-2 pr-1">
                    {confirmModalNotes.map((note) => (
                      <div
                        key={note.id}
                        className="rounded-lg border border-slate-200 dark:border-slate-700/60 bg-white dark:bg-slate-900/60 p-2.5 text-xs shadow-xs"
                      >
                        <div className="flex items-center justify-between gap-2 mb-1">
                          <span className="font-semibold text-slate-900 dark:text-white">
                            {note.reviewer_name}
                          </span>
                          <span className="text-[10px] text-slate-400">
                            {new Date(note.created_at).toLocaleDateString("id-ID", {
                              day: "numeric",
                              month: "short",
                              hour: "2-digit",
                              minute: "2-digit",
                            })}
                          </span>
                        </div>
                        <p className="text-slate-600 dark:text-slate-300 whitespace-pre-wrap leading-relaxed">
                          {note.notes}
                        </p>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              <div>
                <label
                  htmlFor="reviewer-notes"
                  className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5"
                >
                  Catatan Peninjau
                  {confirmModal.targetStatus === "draft" && (
                    <span className="ml-1 text-rose-500">* (Wajib sertakan alasan perbaikan)</span>
                  )}
                </label>
                <textarea
                  id="reviewer-notes"
                  rows={3}
                  value={confirmModal.notes}
                  onChange={(e) =>
                    setConfirmModal((prev) => (prev ? { ...prev, notes: e.target.value } : null))
                  }
                  placeholder={
                    confirmModal.targetStatus === "draft"
                      ? "Jelaskan bagian yang perlu disempurnakan atau direvisi oleh penulis..."
                      : "Catatan opsional mengenai kelayakan atau arahan publikasi..."
                  }
                  className="admin-input !h-auto py-2.5 text-xs"
                />
              </div>
            </div>

            {/* Footer Aksi */}
            <div className="border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 p-4 flex items-center justify-end gap-2">
              <button
                type="button"
                onClick={() => setConfirmModal(null)}
                className="admin-button-secondary text-xs !min-h-9"
              >
                Batal
              </button>

              <button
                type="button"
                onClick={executeTransition}
                disabled={
                  isPending ||
                  (confirmModal.targetStatus === "draft" && !confirmModal.notes.trim())
                }
                className="admin-button text-xs !min-h-9 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {isPending
                  ? "Memprosesâ€¦"
                  : confirmModal.targetStatus === "approved"
                  ? "Konfirmasi Persetujuan"
                  : confirmModal.targetStatus === "published"
                  ? "Terbitkan Sekarang"
                  : confirmModal.targetStatus === "draft"
                  ? "Kembalikan ke Draf"
                  : "Simpan Perubahan"}
              </button>

            </div>
          </div>
        </div>,
        document.body
      )}

      {/* Cuba Quick Review Notes Modal Dialog */}
      {viewNotesItem && mounted && createPortal(
        <div
          role="dialog"
          aria-modal="true"
          className="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-md overflow-y-auto animate-in fade-in duration-200"
          onClick={(e) => {
            if (e.target === e.currentTarget) setViewNotesItem(null);
          }}
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) setViewNotesItem(null);
          }}
        >
          <div
            className="w-full max-w-2xl max-h-[85vh] rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl flex flex-col overflow-hidden"
            onClick={(e) => e.stopPropagation()}
            onMouseDown={(e) => e.stopPropagation()}
          >
            {/* Header Dialog */}
            <div className="border-b border-slate-100 dark:border-slate-800 p-5 flex items-center justify-between shrink-0">
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-sky-50 text-sky-600 dark:bg-sky-950/40 dark:text-sky-400">
                  <AdminIcon name="message" className="h-5 w-5" />
                </div>
                <div>
                  <h3 className="text-base font-extrabold text-slate-900 dark:text-white tracking-tight line-clamp-1">
                    {viewNotesItem.title}
                  </h3>
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    Diskusi Editorial Â· Modul {reviewModuleLabels[viewNotesItem.module]} Â· Oleh {viewNotesItem.author || "Penulis"}
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => setViewNotesItem(null)}
                className="rounded-lg p-1 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                aria-label="Tutup dialog"
              >
                <AdminIcon name="x" className="h-5 w-5" />
              </button>
            </div>

            {/* Modal Body with CubaReviewNotesCard */}
            <div className="p-5 overflow-y-auto grow">
              {isLoadingNotes ? (
                <div className="space-y-3 p-4 animate-pulse">
                  <div className="h-4 w-40 bg-slate-200 dark:bg-slate-800 rounded" />
                  <div className="h-20 bg-slate-100 dark:bg-slate-800/60 rounded-xl" />
                </div>
              ) : (
                <CubaReviewNotesCard
                  entityType={viewNotesItem.module}
                  entityId={viewNotesItem.id}
                  contentTitle={viewNotesItem.title}
                  notes={notesForItem}
                  canAddNote={true}
                  onNoteAdded={(newNote) => setNotesForItem((prev) => [newNote, ...prev])}
                />
              )}
            </div>

            {/* Footer */}
            <div className="border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 p-4 flex items-center justify-between shrink-0">
              <Link
                href={reviewModuleHrefs[viewNotesItem.module] ? reviewModuleHrefs[viewNotesItem.module](viewNotesItem.id) : `/dashboard/${viewNotesItem.module}`}
                className="text-xs font-bold text-sky-700 dark:text-sky-400 hover:underline"
              >
                Buka di Editor Lengkap &rarr;
              </Link>
              <button
                type="button"
                onClick={() => setViewNotesItem(null)}
                className="admin-button-secondary text-xs !min-h-9"
              >
                Tutup
              </button>
            </div>
          </div>
        </div>,
        document.body
      )}

      {/* Cuba Bulk Confirm Modal with Progress Indicator */}
      <CubaBulkConfirmModal
        isOpen={isBulkModalOpen}
        action={bulkAction}
        items={selectedReviewItems}
        isProcessing={isBulkProcessing}
        progress={bulkProgress}
        result={bulkResult}
        onConfirm={handleConfirmBulk}
        onClose={handleCloseBulkModal}
      />
    </div>
  );
}
