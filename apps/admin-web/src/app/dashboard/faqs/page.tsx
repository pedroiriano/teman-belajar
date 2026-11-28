"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import {
  archiveFAQCategoryAction,
  createFAQAction,
  createFAQCategoryAction,
  getFAQWorkspaceAction,
  transitionFAQAction,
  updateFAQAction,
  type FAQCategory,
  type FAQInput,
  type FAQItem,
} from "@/app/actions/faq";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { CubaSelect2 } from "@/components/cuba-select2";
import MediaPicker from "@/components/media/MediaPicker";
import { handleTabKeyboard } from "@/lib/tab-keyboard";
import { useCubaDialogFocus } from "@/components/cuba-runtime";

const emptySubscribe = () => () => {};

type StatusFilter = "all" | FAQItem["status"];

const STORAGE_KEY = "tb_admin_draft_faq";

const slugify = (value: string) =>
  value
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "");

const faqStatusBadgeClasses: Record<string, string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

const statusLabels: Record<string, string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  archived: "Diarsipkan",
};

const statusOptions = [
  { value: "all", label: "Semua Status" },
  { value: "draft", label: "Draf" },
  { value: "in_review", label: "Peninjauan" },
  { value: "approved", label: "Disetujui" },
  { value: "published", label: "Terbit" },
  { value: "archived", label: "Diarsipkan" },
];

const tableHeaders: ColumnHeader[] = [
  { key: "question", label: "Pertanyaan & Ringkasan", sortable: true },
  { key: "category", label: "Kategori", width: "w-44" },
  { key: "order", label: "Urutan", align: "center", width: "w-20" },
  { key: "status", label: "Status", align: "center", width: "w-32" },
  { key: "updated", label: "Pembaruan", align: "center", width: "w-28" },
  { key: "actions", label: "Aksi", align: "right", width: "w-28" },
];

const emptyDraft: FAQInput = {
  category_id: "",
  slug: "",
  question: "",
  answer: "",
  sort_order: 1,
  media_asset_id: null,
  media_alt: null,
  seo_title: "",
  meta_description: "",
  indexable: true,
};

export default function FAQWorkspacePage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">("catalog");

  // Data State
  const [categories, setCategories] = useState<FAQCategory[]>([]);
  const [items, setItems] = useState<FAQItem[]>([]);
  const [roles, setRoles] = useState<string[]>([]);
  const [selected, setSelected] = useState<FAQItem | null>(null);
  const [draft, setDraft] = useState<FAQInput>(() => {
    if (typeof window === "undefined") return emptyDraft;
    try {
      const saved = sessionStorage.getItem(STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (parsed && typeof parsed === "object" && parsed.question) return {...emptyDraft, ...parsed};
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
  const [appliedQuery, setAppliedQuery] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [category, setCategory] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [pagination, setPagination] = useState({
    page: 1,
    page_size: 10,
    total: 0,
    total_pages: 0,
  });

  // Modal Category Management State
  const [categoryModalOpen, setCategoryModalOpen] = useState(false);
  const [newCatName, setNewCatName] = useState("");
  const [newCatSlug, setNewCatSlug] = useState("");
  const [newCatDesc, setNewCatDesc] = useState("");
  const [newCatOrder, setNewCatOrder] = useState(1);
  const [catError, setCatError] = useState("");

  // Modal Transition State
  const [transitionModalOpen, setTransitionModalOpen] = useState(false);
  const [targetTransition, setTargetTransition] = useState<FAQItem["status"] | null>(null);

  // Error Alert Ref
  const errorRef = useRef<HTMLDivElement>(null);
  const categoryDialogRef = useRef<HTMLDivElement>(null);
  const transitionDialogRef = useRef<HTMLDivElement>(null);
  useCubaDialogFocus(categoryModalOpen, categoryDialogRef);
  useCubaDialogFocus(transitionModalOpen, transitionDialogRef);

  const canWrite = roles.some((role) =>
    ["Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Portal Administrator", "Reviewer"].includes(role)
  );

  const activeCategories = useMemo(
    () => categories.filter((item) => item.status === "active"),
    [categories]
  );

  const load = useCallback(
    async (selectId?: string) => {
      setLoading(true);
      const result = await getFAQWorkspaceAction({
        q: appliedQuery,
        status,
        categoryId: category,
        page,
        pageSize,
      });
      if (!result.success) {
        setError(result.error);
        setLoading(false);
        return;
      }
      if (
        result.pagination.total_pages > 0 &&
        result.pagination.page > result.pagination.total_pages
      ) {
        setPage(result.pagination.total_pages);
        setLoading(false);
        return;
      }
      setCategories(result.categories);
      setItems(result.items);
      setRoles(result.roles);
      setPagination(result.pagination);
      setError("");
      setLoading(false);
      if (selectId)
        setSelected(result.items.find((item) => item.id === selectId) || null);
      else
        setSelected((current) =>
          current
            ? result.items.find((item) => item.id === current.id) || null
            : null
        );
    },
    [appliedQuery, category, page, pageSize, status]
  );

  useAdminLiveData(load);

  useEffect(() => {
    let active = true;
    void getFAQWorkspaceAction({
      q: appliedQuery,
      status,
      categoryId: category,
      page,
      pageSize,
    }).then((result) => {
      if (!active) return;
      if (!result.success) {
        setError(result.error);
        setLoading(false);
        return;
      }
      if (
        result.pagination.total_pages > 0 &&
        result.pagination.page > result.pagination.total_pages
      ) {
        setPage(result.pagination.total_pages);
        setLoading(false);
        return;
      }
      setCategories(result.categories);
      setItems(result.items);
      setPagination(result.pagination);
      setRoles(result.roles);
      setLoading(false);
    });
    return () => {
      active = false;
    };
  }, [appliedQuery, category, page, pageSize, status]);

  useEffect(() => {
    if (!mounted || !creating) return;
    try {
      if (draft.question || draft.answer) sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
    } catch { /* Ignore unavailable session storage. */ }
  }, [mounted, creating, draft]);

  // Scroll lock for modals
  useEffect(() => {
    if (!categoryModalOpen && !transitionModalOpen) return;
    const prevBody = document.body.style.overflow;
    const prevHtml = document.documentElement.style.overflow;
    document.body.style.overflow = "hidden";
    document.documentElement.style.overflow = "hidden";

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) {
        setCategoryModalOpen(false);
        setTransitionModalOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prevBody;
      document.documentElement.style.overflow = prevHtml;
    };
  }, [categoryModalOpen, transitionModalOpen, busy]);

  // Metrics
  const metrics = useMemo(() => {
    const total = pagination.total || items.length;
    const published = items.filter((i) => i.status === "published").length;
    const inReview = items.filter((i) => i.status === "in_review").length;
    const draftCount = items.filter((i) => i.status === "draft").length;
    const activeCats = activeCategories.length;
    return { total, published, inReview, draftCount, activeCats };
  }, [pagination.total, items, activeCategories]);

  const setField = <K extends keyof FAQInput>(key: K, value: FAQInput[K]) =>
    setDraft((curr) => ({ ...curr, [key]: value }));

  const choose = (item: FAQItem) => {
    setSelected(item);
    setDraft({
      category_id: item.category_id,
      slug: item.slug,
      question: item.question,
      answer: item.answer,
      sort_order: item.sort_order,
      media_asset_id: item.media_asset_id || null,
      media_alt: item.media_alt || null,
      seo_title: item.seo_title || "",
      meta_description: item.meta_description || "",
      indexable: item.indexable,
      expected_version: item.version,
    });
    setCreating(false);
    setError("");
    setNotice("");
    setActiveTab("workspace");
  };

  const startCreate = () => {
    const defaultCatId = activeCategories[0]?.id || "";
    setSelected(null);
    setDraft({
      ...emptyDraft,
      category_id: defaultCatId,
    });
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

  const triggerError = (msg: string) => {
    setError(msg);
    setTimeout(() => {
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }, 50);
  };

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!draft.question.trim()) {
      triggerError("Pertanyaan FAQ wajib diisi.");
      return;
    }
    if (!draft.answer.trim()) {
      triggerError("Jawaban FAQ wajib diisi.");
      return;
    }
    if (!draft.category_id) {
      triggerError("Kategori FAQ wajib dipilih.");
      return;
    }

    setBusy(true);
    setError("");

    const result = selected
      ? await updateFAQAction(selected.id, draft)
      : await createFAQAction(draft);

    setBusy(false);

    if (!result.success) {
      triggerError(result.error || "Gagal menyimpan FAQ.");
      return;
    }

    try { sessionStorage.removeItem(STORAGE_KEY); } catch { /* Ignore unavailable session storage. */ }

    if (result.data) {
      choose(result.data);
    }
    setNotice(selected ? "FAQ berhasil diperbarui." : "FAQ baru berhasil dibuat.");
    await load(result.data?.id);
  };

  const handleConfirmTransition = async () => {
    if (!selected || !targetTransition) return;
    setBusy(true);
    const result = await transitionFAQAction(selected.id, targetTransition);
    setBusy(false);
    setTransitionModalOpen(false);

    if (!result.success) {
      triggerError(result.error || "Gagal mengubah status FAQ.");
      return;
    }

    setNotice(`Status FAQ berhasil diubah menjadi ${statusLabels[targetTransition]}.`);
    await load(selected.id);
  };

  const handleCreateCategory = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newCatName.trim()) {
      setCatError("Nama kategori wajib diisi.");
      return;
    }
    const catSlug = newCatSlug.trim() || slugify(newCatName);
    setBusy(true);
    setCatError("");

    const res = await createFAQCategoryAction({
      name: newCatName.trim(),
      slug: catSlug,
      description: newCatDesc.trim(),
      sort_order: Number(newCatOrder) || 1,
    });
    setBusy(false);

    if (!res.success) {
      setCatError(res.error || "Gagal membuat kategori FAQ.");
      return;
    }

    setNewCatName("");
    setNewCatSlug("");
    setNewCatDesc("");
    setNewCatOrder(1);
    setNotice("Kategori FAQ baru berhasil ditambahkan.");
    await load();
  };

  const handleArchiveCategory = async (id: string, name: string) => {
    if (!confirm(`Arsipkan kategori "${name}"? FAQ terkait tetap ada tetapi kategori ditandai arsip.`)) return;
    setBusy(true);
    const res = await archiveFAQCategoryAction(id);
    setBusy(false);

    if (!res.success) {
      setCatError(res.error || "Gagal mengarsipkan kategori.");
      return;
    }
    setNotice(`Kategori "${name}" berhasil diarsipkan.`);
    await load();
  };

  const actions: Array<{ status: FAQItem["status"]; label: string }> = [];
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

  const categorySelectOptions = useMemo(
    () =>
      activeCategories.map((c) => ({
        value: c.id,
        label: c.name,
        sublabel: c.description ? c.description.slice(0, 50) + "..." : undefined,
      })),
    [activeCategories]
  );

  const filterCategoryOptions = useMemo(
    () => [
      { value: "", label: "Semua Kategori" },
      ...activeCategories.map((c) => ({
        value: c.id,
        label: c.name,
      })),
    ],
    [activeCategories]
  );

  const isSessionError =
    error.toLowerCase().includes("sesi") ||
    error.toLowerCase().includes("unauthorized") ||
    error.toLowerCase().includes("token");

  return (
    <div className="admin-page space-y-6" data-cuba-page="faqs">
      <ContentChangeRequestLink entityType="faq" entityId={selected?.id} />
      {/* Top Breadcrumb & Live Context Bar */}
      <header className="admin-page-header">
        <div>
          <p className="admin-kicker">Pusat Bantuan &amp; Layanan Informasi</p>
          <h1 className="admin-page-title">Tanya Jawab (FAQ)</h1>
          <p className="admin-page-copy">
            Kelola pertanyaan umum, jawaban terstruktur, dan kategorisasi bantuan untuk kemudahan penelusuran pembelajar.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          {canWrite && (
            <button
              type="button"
              className="admin-button-secondary text-xs font-bold"
              onClick={() => setCategoryModalOpen(true)}
            >
              Kelola Kategori FAQ
            </button>
          )}
          {canWrite && (
            <button
              type="button"
              className="admin-button flex items-center gap-2 text-xs font-bold"
              onClick={startCreate}
            >
              <AdminIcon name="plus" className="h-4 w-4" />
              Buat FAQ Baru
            </button>
          )}
        </div>
      </header>

      {/* Overview Statistics Cards */}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
            Total Pertanyaan
          </p>
          <p className="mt-1 text-2xl font-black text-slate-900 dark:text-white">
            {metrics.total}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Pertanyaan terdaftar
          </p>
        </div>
        <div className="admin-card p-4">
          <p className="text-[11px] font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">
            Terbit (Publik)
          </p>
          <p className="mt-1 text-2xl font-black text-emerald-600 dark:text-emerald-400">
            {metrics.published}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Tayang di pusat bantuan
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
            Menunggu review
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
            Penyusunan draf
          </p>
        </div>
        <div className="admin-card p-4 col-span-2 sm:col-span-1">
          <p className="text-[11px] font-bold text-sky-600 dark:text-sky-400 uppercase tracking-wider">
            Kategori Aktif
          </p>
          <p className="mt-1 text-2xl font-black text-sky-600 dark:text-sky-400">
            {metrics.activeCats}
          </p>
          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
            Topik bantuan aktif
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
      <div className="flex flex-wrap items-center gap-2 border-b border-slate-200 dark:border-slate-800 pb-2" role="tablist" aria-label="Ruang kerja FAQ" onKeyDown={handleTabKeyboard}>
        <button
          type="button"
          onClick={cancelWorkspace}
          role="tab" id="faq-catalog-tab" aria-controls="faq-catalog-panel" aria-selected={activeTab === "catalog"} tabIndex={activeTab === "catalog" ? 0 : -1}
          className={`flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold transition-all ${
            activeTab === "catalog"
              ? "bg-sky-600 text-white shadow-sm shadow-sky-600/20"
              : "bg-white text-slate-600 hover:bg-slate-100 hover:text-slate-900 border border-slate-200 dark:bg-slate-900 dark:text-slate-400 dark:border-slate-800 dark:hover:bg-slate-800"
          }`}
        >
          <AdminIcon name="list" className="h-4 w-4" />
          Katalog FAQ
          <span
            className={`ml-1 rounded-full px-2 py-0.5 text-[10px] font-black ${
              activeTab === "catalog"
                ? "bg-white/20 text-white"
                : "bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
            }`}
          >
            {pagination.total}
          </span>
        </button>

        <button
          type="button"
          role="tab" id="faq-workspace-tab" aria-controls="faq-workspace-panel" aria-selected={activeTab === "workspace"} tabIndex={activeTab === "workspace" ? 0 : -1}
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
          {selected
            ? `Editor FAQ: ${selected.question.slice(0, 24)}...`
            : "Workspace / Form FAQ"}
        </button>
      </div>

      {/* TAB 1: KATALOG FAQ (AdminDataTable) */}
      {activeTab === "catalog" && (
        <div className="space-y-4" role="tabpanel" id="faq-catalog-panel" aria-labelledby="faq-catalog-tab" tabIndex={0}>
          <AdminDataTable
            title="Daftar Pertanyaan & Jawaban"
            sortScope="page"
            description="Katalog tanya jawab bantuan terstruktur untuk peserta."
            itemCount={pagination.total}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setAppliedQuery(q.trim());
              setPage(1);
            }}
            searchPlaceholder="Cari pertanyaan atau jawaban..."
            statusFilter={status}
            statusOptions={statusOptions}
            onStatusFilterChange={(s) => {
              setStatus(s as StatusFilter);
              setPage(1);
            }}
            loading={loading}
            emptyState="Tidak ada data FAQ yang sesuai filter."
            page={pagination.page}
            pageSize={pagination.page_size}
            total={pagination.total}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
            actions={
              <div className="flex items-center gap-2">
                <CubaSelect2
                  value={category}
                  onChange={(val) => {
                    setCategory(val);
                    setPage(1);
                  }}
                  options={filterCategoryOptions}
                  placeholder="Semua Kategori"
                  className="w-48"
                  triggerClassName="!h-9 text-xs"
                />
              </div>
            }
          >
            {items.map((item) => (
              <tr
                key={item.id}
                className="group border-b border-slate-100 transition hover:bg-slate-50/70 dark:border-slate-800/80 dark:hover:bg-slate-800/40"
              >
                {/* Pertanyaan & Cuplikan Jawaban */}
                <td className="py-3 px-4">
                  <button
                    type="button"
                    onClick={() => choose(item)}
                    className="text-left font-bold text-slate-900 group-hover:text-sky-600 dark:text-white dark:group-hover:text-sky-400 transition-colors"
                  >
                    {item.question}
                  </button>
                  <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 truncate max-w-md">
                    {item.answer.replace(/<[^>]*>?/gm, "").slice(0, 100)}...
                  </p>
                </td>

                {/* Kategori */}
                <td className="py-3 px-4 text-xs font-semibold text-slate-600 dark:text-slate-300">
                  <span className="inline-flex items-center gap-1 rounded-md bg-slate-100 px-2 py-0.5 text-xs text-slate-700 dark:bg-slate-800 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
                    {item.category_name}
                  </span>
                </td>

                {/* Urutan */}
                <td className="py-3 px-4 text-center font-mono text-xs text-slate-500 dark:text-slate-400">
                  #{item.sort_order}
                </td>

                {/* Status */}
                <td className="py-3 px-4 text-center">
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      faqStatusBadgeClasses[item.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {statusLabels[item.status] || item.status}
                  </span>
                </td>

                {/* Terakhir Diperbarui */}
                <td className="py-3 px-4 text-center text-xs font-mono text-slate-500 dark:text-slate-400">
                  {item.updated_at ? new Date(item.updated_at).toLocaleDateString("id-ID") : "-"}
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
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* TAB 2: WORKSPACE / FORM EDITOR FAQ */}
      {activeTab === "workspace" && (
        <form onSubmit={submit} className="space-y-6" role="tabpanel" id="faq-workspace-panel" aria-labelledby="faq-workspace-tab" tabIndex={0}>

          {/* Section 1: Pertanyaan & Jawaban Lengkap */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  1. Pertanyaan &amp; Jawaban Bantuan
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Kalimat pertanyaan yang sering diajukan dan jawaban yang jelas bagi pembelajar.
                </p>
              </div>
              {selected && (
                <div className="flex items-center gap-2">
                  <span className="text-xs text-slate-500">Status:</span>
                  <span
                    className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                      faqStatusBadgeClasses[selected.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {statusLabels[selected.status] || selected.status}
                  </span>
                </div>
              )}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Kalimat Pertanyaan <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  value={draft.question}
                  disabled={!editable}
                  onChange={(e) => {
                    const q = e.target.value;
                    setField("question", q);
                    if (creating) setField("slug", slugify(q));
                  }}
                  placeholder="Contoh: Bagaimana cara mengunduh sertifikat pelatihan setelah lulus?"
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
                  onChange={(e) => setField("slug", slugify(e.target.value))}
                  placeholder="cara-mengunduh-sertifikat"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Kategori FAQ <span className="text-rose-500">*</span>
                </label>
                <CubaSelect2
                  value={draft.category_id}
                  disabled={!editable}
                  onChange={(val) => setField("category_id", val)}
                  options={categorySelectOptions}
                  placeholder="Pilih kategori bantuan..."
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Urutan Penayangan (Sort Order)
                </label>
                <input
                  type="number"
                  min={1}
                  max={999}
                  value={draft.sort_order}
                  disabled={!editable}
                  onChange={(e) => setField("sort_order", Number(e.target.value) || 1)}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Jawaban Lengkap <span className="text-rose-500">*</span>
                </label>
                <textarea
                  rows={6}
                  value={draft.answer}
                  disabled={!editable}
                  onChange={(e) => setField("answer", e.target.value)}
                  placeholder="Tuliskan jawaban yang komprehensif, runtut, dan mudah dipahami..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Section 2: Media Pendukung & Lampiran */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                2. Ilustrasi / Media Pendukung (Opsional)
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Sematkan tangkapan layar langkah panduan dari pustaka media MinIO.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-2 md:col-span-2">
                <div className="flex items-center gap-3">
                  {editable && (
                    <MediaPicker
                      buttonLabel="Pilih Gambar dari Pustaka Media"
                      imageOnly
                      onSelect={(m) => {
                        setField("media_asset_id", m.id);
                        setField("media_alt", m.insertion_alt_text || m.alt_text || "Ilustrasi FAQ");
                      }}
                    />
                  )}
                  {draft.media_asset_id && (
                    <div className="flex items-center gap-2 rounded-xl border border-sky-200 bg-sky-50 px-3 py-1.5 text-xs text-sky-800 dark:border-sky-900/60 dark:bg-sky-950/40 dark:text-sky-300 font-mono">
                      <span>ID Media: {draft.media_asset_id}</span>
                      {editable && (
                        <button
                          type="button"
                          onClick={() => {
                            setField("media_asset_id", null);
                            setField("media_alt", null);
                          }}
                          className="text-rose-600 hover:text-rose-800 font-bold ml-1"
                        >
                          ✕
                        </button>
                      )}
                    </div>
                  )}
                </div>
              </div>

              {draft.media_asset_id && (
                <div className="space-y-1 md:col-span-2">
                  <label className="block font-bold text-slate-700 dark:text-slate-300">
                    Teks Aksesibilitas Gambar (Alt Text)
                  </label>
                  <input
                    type="text"
                    value={draft.media_alt || ""}
                    disabled={!editable}
                    onChange={(e) => setField("media_alt", e.target.value)}
                    placeholder="Deskripsi gambar untuk pembaca tuna netra"
                    className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                  />
                </div>
              )}
            </div>
          </div>

          {/* Section 3: Pengaturan SEO */}
          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                3. Pengaturan SEO &amp; Pencarian
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Optimasi kata kunci bantuan di mesin pencari.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Judul SEO
                </label>
                <input
                  type="text"
                  value={draft.seo_title}
                  disabled={!editable}
                  onChange={(e) => setField("seo_title", e.target.value)}
                  placeholder={draft.question || "Meta Title untuk mesin pencari"}
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block font-bold text-slate-700 dark:text-slate-300">
                  Deskripsi Meta
                </label>
                <input
                  type="text"
                  value={draft.meta_description}
                  disabled={!editable}
                  onChange={(e) => setField("meta_description", e.target.value)}
                  placeholder="Ringkasan jawaban untuk snippet pencarian"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="md:col-span-2 pt-2">
                <label className="flex items-center gap-2.5 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={draft.indexable}
                    disabled={!editable}
                    onChange={(e) => setField("indexable", e.target.checked)}
                    className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                  />
                  <span className="font-bold text-slate-800 dark:text-slate-200 text-xs">
                    Izinkan mesin pencari mengindeks FAQ ini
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
                  {busy ? "Menyimpan..." : selected ? "Perbarui FAQ" : "Simpan Draf FAQ"}
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {/* MODAL 1: KELOLA KATEGORI FAQ (Portal z-[100]) */}
      {mounted && categoryModalOpen && (
        createPortal(
          <div
            className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 backdrop-blur-sm p-4 overflow-y-auto"
            onClick={() => {
              if (!busy) setCategoryModalOpen(false);
            }}
          >
            <div
              className="w-full max-w-2xl rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-800 dark:bg-slate-900 text-slate-900 dark:text-white max-h-[90vh] overflow-y-auto space-y-5"
              role="dialog" aria-modal="true" aria-labelledby="faq-category-title" tabIndex={-1} ref={categoryDialogRef}
              onClick={(e) => e.stopPropagation()}
            >
              <div className="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
                <div>
                  <h3 id="faq-category-title" className="text-base font-extrabold">
                    Kelola Kategori Bantuan (FAQ)
                  </h3>
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    Tambah kategori baru atau nonaktifkan kategori yang tidak digunakan.
                  </p>
                </div>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => setCategoryModalOpen(false)}
                  aria-label="Tutup kategori FAQ"
                  className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800"
                >
                  ✕
                </button>
              </div>

              {catError && (
                <div className="rounded-xl border border-rose-300 bg-rose-50 p-3 text-xs font-bold text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300">
                  {catError}
                </div>
              )}

              {/* Form Tambah Kategori Baru */}
              <form onSubmit={handleCreateCategory} className="rounded-xl border border-sky-200 bg-sky-50/50 p-4 dark:border-sky-900/60 dark:bg-sky-950/20 space-y-3 text-xs">
                <p className="font-bold text-slate-900 dark:text-white">
                  + Tambah Kategori Baru:
                </p>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <div>
                    <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                      Nama Kategori <span className="text-rose-500">*</span>
                    </label>
                    <input
                      type="text"
                      placeholder="Contoh: Akun & Autentikasi"
                      value={newCatName}
                      onChange={(e) => {
                        setNewCatName(e.target.value);
                        setNewCatSlug(slugify(e.target.value));
                      }}
                      className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                    />
                  </div>
                  <div>
                    <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                      Slug URL <span className="text-rose-500">*</span>
                    </label>
                    <input
                      type="text"
                      placeholder="akun-autentikasi"
                      value={newCatSlug}
                      onChange={(e) => setNewCatSlug(slugify(e.target.value))}
                      className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 font-mono text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                    />
                  </div>
                  <div className="sm:col-span-2">
                    <label className="block font-bold text-slate-700 dark:text-slate-300 mb-1">
                      Deskripsi Kategori
                    </label>
                    <input
                      type="text"
                      placeholder="Pertanyaan seputar login, kata sandi, dan profil pengguna"
                      value={newCatDesc}
                      onChange={(e) => setNewCatDesc(e.target.value)}
                      className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                    />
                  </div>
                </div>
                <div className="flex justify-end pt-1">
                  <button
                    type="submit"
                    disabled={busy}
                    className="admin-button !py-2 !px-4 text-xs font-bold"
                  >
                    {busy ? "Menyimpan..." : "Simpan Kategori"}
                  </button>
                </div>
              </form>

              {/* Daftar Kategori Terdaftar */}
              <div className="space-y-2">
                <p className="font-bold text-slate-900 dark:text-white text-xs">
                  Daftar Kategori Saat Ini ({categories.length}):
                </p>
                <div className="divide-y divide-slate-100 rounded-xl border border-slate-200 dark:divide-slate-800 dark:border-slate-800 text-xs">
                  {categories.map((c) => (
                    <div
                      key={c.id}
                      className="flex items-center justify-between p-3 hover:bg-slate-50 dark:hover:bg-slate-800/50"
                    >
                      <div>
                        <div className="flex items-center gap-2">
                          <span className="font-bold text-slate-900 dark:text-white">
                            {c.name}
                          </span>
                          <span className="font-mono text-[10px] text-slate-400">
                            /{c.slug}
                          </span>
                          {c.status === "archived" && (
                            <span className="rounded bg-slate-100 px-1.5 py-0.2 text-[10px] text-slate-500 dark:bg-slate-800">
                              Arsip
                            </span>
                          )}
                        </div>
                        {c.description && (
                          <p className="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                            {c.description}
                          </p>
                        )}
                      </div>
                      {c.status === "active" && (
                        <button
                          type="button"
                          disabled={busy}
                          onClick={() => handleArchiveCategory(c.id, c.name)}
                          className="rounded-lg px-2.5 py-1 text-[11px] font-bold text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition"
                        >
                          Arsipkan
                        </button>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>,
          document.body
        )
      )}

      {/* MODAL 2: KONFIRMASI PERUBAHAN STATUS FAQ (Portal z-[100]) */}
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
              role="dialog" aria-modal="true" aria-labelledby="faq-transition-title" tabIndex={-1} ref={transitionDialogRef}
              onClick={(e) => e.stopPropagation()}
            >
              <h3 id="faq-transition-title" className="text-base font-extrabold">
                Konfirmasi Perubahan Status
              </h3>
              <p className="mt-2 text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                Apakah Anda yakin ingin memindahkan FAQ{" "}
                <span className="font-bold text-slate-900 dark:text-white">
                  &ldquo;{selected?.question}&rdquo;
                </span>{" "}
                ke status <span className="font-bold text-sky-600 dark:text-sky-400">{statusLabels[targetTransition]}</span>?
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
