"use client";

import { useAdminLiveData } from "@/hooks/use-admin-live-data";

import { ContentChangeRequestLink } from "@/components/content-change-request-link";

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { createPortal } from "react-dom";
import Link from "next/link";
import {
  createKnowledgeAction,
  createKnowledgeRevisionAction,
  getAdminKnowledgeAction,
  getAdminKnowledgeDetailAction,
  getKnowledgeHierarchyAction,
  transitionKnowledgeAction,
} from "@/app/actions/knowledge";
import { AdminIcon } from "@/components/admin-icon";
import { AdminDataTable, type ColumnHeader } from "@/components/admin-data-table";
import { CubaSelect2, type CubaSelect2Option } from "@/components/cuba-select2";
import MediaPicker from "@/components/media/MediaPicker";
import { CubaMarkdownEditor } from "@/components/editor/cuba-markdown-editor";
import { mediaMarkdown, mediaUsagesFromMarkdown } from "@/components/media/insertion";
import type { MediaSelection } from "@/components/media/types";
import { emptySEOValue, type SEOFormValue } from "@/components/seo/types";
import { flattenKnowledgeNodes, type KnowledgeNode } from "@/types/knowledge-hierarchy";
import { useUnsavedChangesGuard } from "@/hooks/use-unsaved-changes-guard";
import { knowledgeTransitions } from "@/lib/knowledge-transitions";
import { KnowledgeTransitionFeedback } from "@/components/knowledge-transition-feedback";
import {
  DEFAULT_PASSPORT_INPUT,
  KnowledgePassportAndShieldPanel,
  KnowledgeWizardHeader,
  type KnowledgeTemplatePreset,
} from "@/components/knowledge/KnowledgeGovernancePanel";
import type { KnowledgePassportInput } from "@/app/actions/knowledge";

const emptySubscribe = () => () => {};

export interface KnowledgeArticleItem {
  id: string;
  title: string;
  slug: string;
  status: "draft" | "in_review" | "approved" | "published" | "rejected" | "archived";
  current_revision_no: number;
  published_revision_no?: number | null;
  created_at?: string;
  updated_at?: string;
  summary?: string;
}

interface KnowledgeDraft {
  title: string;
  slug: string;
  summary: string;
  body: string;
  primary_node_id: string;
  seo_title: string;
  seo_description: string;
  indexable: boolean;
  passport: KnowledgePassportInput;
}



const STORAGE_KEY = "tb_admin_draft_knowledge";

const emptyDraft: KnowledgeDraft = {
  title: "",
  slug: "",
  summary: "",
  body: "",
  primary_node_id: "",
  seo_title: "",
  seo_description: "",
  indexable: true,
  passport: DEFAULT_PASSPORT_INPUT,
};

const statusLabels: Record<KnowledgeArticleItem["status"], string> = {
  draft: "Draf",
  in_review: "Peninjauan",
  approved: "Disetujui",
  published: "Terbit",
  rejected: "Perlu Revisi",
  archived: "Diarsipkan",
};

const statusBadgeClasses: Record<KnowledgeArticleItem["status"], string> = {
  published: "cuba-badge-success",
  approved: "cuba-badge-primary",
  in_review: "cuba-badge-warning",
  rejected: "cuba-badge-danger",
  draft: "cuba-badge-neutral",
  archived: "cuba-badge-neutral",
};

const tableHeaders: ColumnHeader[] = [
  { key: "title", label: "Judul & Slug Artikel", sortable: true },
  { key: "status", label: "Status", sortable: true, align: "center", width: "w-32" },
  { key: "version", label: "Revisi (Aktif / Terbit)", align: "center", width: "w-36" },
  { key: "updated_at", label: "Terakhir Diperbarui", sortable: true, align: "center", width: "w-36" },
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

export default function KnowledgeAdminPage() {
  const mounted = useSyncExternalStore(emptySubscribe, () => true, () => false);

  // Tab State: "catalog" vs "workspace"
  const [activeTab, setActiveTab] = useState<"catalog" | "workspace">(() => {
    if (typeof window === "undefined") return "catalog";
    const params = new URLSearchParams(window.location.search);
    return params.get("create") === "true" || params.get("id") ? "workspace" : "catalog";
  });

  // Data State
  const [articles, setArticles] = useState<KnowledgeArticleItem[]>([]);
  const [nodes, setNodes] = useState<KnowledgeNode[]>([]);
  const [roles, setRoles] = useState<string[]>([]);
  const [selected, setSelected] = useState<KnowledgeArticleItem | null>(null);
  const [selectedDetail, setSelectedDetail] = useState<any>(null);

  // Draft state with lazy session storage initialization
  const [draft, setDraft] = useState<KnowledgeDraft>(() => {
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
  const [wizardStep, setWizardStep] = useState<1 | 2 | 3>(1);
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
  const [targetTransition, setTargetTransition] = useState<KnowledgeArticleItem["status"] | null>(null);
  const [transitionError, setTransitionError] = useState("");
  const [loadError, setLoadError] = useState("");

  const errorRef = useRef<HTMLDivElement>(null);

  // Permissions
  const canWrite = roles.some((role) =>
    ["Portal Administrator", "Content Editor"].includes(role)
  );
  const canReview = roles.some((role) =>
    ["Portal Administrator", "Reviewer"].includes(role)
  );

  const editable = canWrite && (!selected || selected.status !== "published" || canReview);

  // Load knowledge articles and hierarchy nodes
  const loadData = useCallback(async () => {
    setLoading(true);
    setLoadError("");
    try {
      const [knowRes, hierRes] = await Promise.all([
        getAdminKnowledgeAction({page, pageSize}),
        getKnowledgeHierarchyAction(),
      ]);

      if (knowRes.success && knowRes.data) {
        setArticles(knowRes.data);
        setServerTotal(knowRes.pagination?.total ?? knowRes.data.length);
        setPage(current => Math.min(current, Math.max(1, knowRes.pagination?.total_pages ?? 1)));
        setRoles(knowRes.roles || []);
      } else {
        setLoadError(knowRes.error || "Gagal memuat artikel pengetahuan");
      }

      if (hierRes.success && hierRes.data) {
        setNodes(hierRes.data.data || []);
      }
    } catch {
      setLoadError("Data pengetahuan belum dapat dimuat. Periksa koneksi dan sesi login Anda.");
    } finally {
      setLoading(false);
    }
  }, [page, pageSize]);

  useAdminLiveData(loadData);

  useEffect(() => {
    let active = true;
    void Promise.all([
      getAdminKnowledgeAction({page, pageSize}),
      getKnowledgeHierarchyAction(),
    ]).then(([knowRes, hierRes]) => {
      if (!active) return;
      setLoading(false);
      if (knowRes.success && knowRes.data) {
        setLoadError("");
        setArticles(knowRes.data);
        setServerTotal(knowRes.pagination?.total ?? knowRes.data.length);
      setPage(current => Math.min(current, Math.max(1, knowRes.pagination?.total_pages ?? 1)));
        setRoles(knowRes.roles || []);
      } else {
        setLoadError(knowRes.error || "Gagal memuat artikel pengetahuan");
      }
      if (hierRes.success && hierRes.data) {
        setNodes(hierRes.data.data || []);
      }
    }).catch(() => {
      if (!active) return;
      setLoading(false);
      setLoadError("Data pengetahuan belum dapat dimuat. Periksa koneksi dan sesi login Anda.");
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
    void getAdminKnowledgeDetailAction(idParam).then((res) => {
      if (!active) return;
      if (res.success && res.data) {
        const detail = res.data;
        setSelected(detail);
        setSelectedDetail(detail);
        setCreating(false);
        setDraft({
          title: detail.title || "",
          slug: detail.slug || "",
          summary: detail.summary || "",
          body: detail.body || detail.current_revision?.body || "",
          primary_node_id: detail.primary_node_id || "",
          seo_title: detail.seo_title || detail.title || "",
          seo_description: detail.seo_description || detail.summary || "",
          indexable: detail.indexable ?? true,
          passport: detail.passport
            ? {
                knowledge_kind: detail.passport.knowledge_kind || "explicit",
                spbe_domain: detail.passport.spbe_domain || DEFAULT_PASSPORT_INPUT.spbe_domain,
                owner_opd_code: detail.passport.owner_opd_code || "",
                owner_opd_name: detail.passport.owner_opd_name || DEFAULT_PASSPORT_INPUT.owner_opd_name,
                kip_classification: detail.passport.kip_classification || "public",
                validity_status: detail.passport.validity_status || "active",
                review_cycle_months: ([6, 12, 24].includes(detail.passport.review_cycle_months)
                  ? detail.passport.review_cycle_months
                  : 12) as 6 | 12 | 24,
                tldr_summary: detail.passport.tldr_summary || "",
                tldr_points: [
                  detail.passport.tldr_points?.[0] || "",
                  detail.passport.tldr_points?.[1] || "",
                  detail.passport.tldr_points?.[2] || "",
                ],
              }
            : DEFAULT_PASSPORT_INPUT,
        });
      }
    });

    return () => {
      active = false;
    };
  }, []);

  // Session Storage Backup (Autosave when creating new)
  useEffect(() => {
    if (!mounted || !creating) return;
    try {
      if (draft.title || draft.body) sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft));
    } catch { /* Ignore unavailable session storage. */ }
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

  // Unsaved changes dirty tracking for form resilience
  const isDirty = useMemo(() => {
    if (activeTab !== "workspace" || busy) return false;
    if (creating) {
      return Boolean(draft.title.trim() || draft.body.trim() || draft.summary.trim());
    }
    if (selectedDetail) {
      const origBody = selectedDetail.body || selectedDetail.current_revision?.body || "";
      return (
        draft.title !== (selectedDetail.title || "") ||
        draft.slug !== (selectedDetail.slug || "") ||
        draft.summary !== (selectedDetail.summary || "") ||
        draft.body !== origBody ||
        draft.primary_node_id !== (selectedDetail.primary_node_id || "") ||
        draft.seo_title !== (selectedDetail.seo_title || selectedDetail.title || "") ||
        draft.seo_description !== (selectedDetail.seo_description || selectedDetail.summary || "") ||
        draft.indexable !== (selectedDetail.indexable ?? true)
      );
    }
    return false;
  }, [activeTab, busy, creating, selectedDetail, draft]);

  const { confirmLeave } = useUnsavedChangesGuard({ isDirty });

  // Flattened hierarchy nodes for CubaSelect2
  const nodeOptions: CubaSelect2Option[] = useMemo(() => {
    const flat = flattenKnowledgeNodes(nodes);
    return flat.map((item) => ({
      value: item.node.id,
      label: item.node.title,
      sublabel: item.path,
    }));
  }, [nodes]);

  // Metrics Overview
  const metrics = useMemo(() => {
    const total = articles.length;
    const published = articles.filter((x) => x.status === "published").length;
    const inReview = articles.filter((x) => x.status === "in_review").length;
    const drafts = articles.filter((x) => x.status === "draft").length;
    return { total, published, inReview, drafts };
  }, [articles]);

  // Filtered and Sorted Articles
  const filteredArticles = useMemo(() => {
    const q = query.trim().toLowerCase();
    let result = articles.filter((item) => {
      const matchQ =
        !q ||
        item.title.toLowerCase().includes(q) ||
        item.slug.toLowerCase().includes(q);
      const matchStatus = statusFilter === "all" || item.status === statusFilter;
      return matchQ && matchStatus;
    });

    result.sort((a, b) => {
      let aVal: any = a[sortKey as keyof KnowledgeArticleItem] ?? "";
      let bVal: any = b[sortKey as keyof KnowledgeArticleItem] ?? "";
      if (sortKey === "updated_at") {
        aVal = new Date(aVal || 0).getTime();
        bVal = new Date(bVal || 0).getTime();
      }
      if (aVal < bVal) return sortDirection === "asc" ? -1 : 1;
      if (aVal > bVal) return sortDirection === "asc" ? 1 : -1;
      return 0;
    });

    return result;
  }, [articles, query, statusFilter, sortKey, sortDirection]);

  // Pagination Slice
  const paginatedArticles = useMemo(() => {
    return filteredArticles;
  }, [filteredArticles]);

  // Open Editor for Existing Article
  const handleEdit = useCallback(async (article: KnowledgeArticleItem) => {
    if (activeTab === "workspace" && !confirmLeave()) return;
    setError("");
    setNotice("");
    setLoading(true);
    const res = await getAdminKnowledgeDetailAction(article.id);
    setLoading(false);

    if (res.success && res.data) {
      const detail = res.data;
      setSelected(detail);
      setSelectedDetail(detail);
      setCreating(false);
      setDraft({
        title: detail.title || "",
        slug: detail.slug || "",
        summary: detail.summary || "",
        body: detail.body || detail.current_revision?.body || "",
        primary_node_id: detail.primary_node_id || "",
        seo_title: detail.seo_title || detail.title || "",
        seo_description: detail.seo_description || detail.summary || "",
        indexable: detail.indexable ?? true,
        passport: detail.passport
          ? {
              knowledge_kind: detail.passport.knowledge_kind || "explicit",
              spbe_domain: detail.passport.spbe_domain || DEFAULT_PASSPORT_INPUT.spbe_domain,
              owner_opd_code: detail.passport.owner_opd_code || "",
              owner_opd_name: detail.passport.owner_opd_name || DEFAULT_PASSPORT_INPUT.owner_opd_name,
              kip_classification: detail.passport.kip_classification || "public",
              validity_status: detail.passport.validity_status || "active",
              review_cycle_months: ([6, 12, 24].includes(detail.passport.review_cycle_months)
                ? detail.passport.review_cycle_months
                : 12) as 6 | 12 | 24,
              tldr_summary: detail.passport.tldr_summary || "",
              tldr_points: [
                detail.passport.tldr_points?.[0] || "",
                detail.passport.tldr_points?.[1] || "",
                detail.passport.tldr_points?.[2] || "",
              ],
            }
          : DEFAULT_PASSPORT_INPUT,
      });
      setWizardStep(1);
      setActiveTab("workspace");
    } else {
      setError(res.error || "Gagal memuat rincian artikel");
    }
  }, [activeTab, confirmLeave]);

  // Open Editor for Creating New Article
  const handleCreateNew = useCallback(() => {
    if (activeTab === "workspace" && !confirmLeave()) return;
    setSelected(null);
    setSelectedDetail(null);
    setCreating(true);
    setError("");
    setNotice("");
    setDraft(emptyDraft);
    setWizardStep(1);
    setActiveTab("workspace");
  }, [activeTab, confirmLeave]);

  const applyTemplate = (preset: KnowledgeTemplatePreset) => {
    setDraft((prev) => ({
      ...prev,
      summary: prev.summary || preset.tldrSummary,
      body: prev.body.trim() ? prev.body : preset.body,
      passport: {
        ...prev.passport,
        knowledge_kind: preset.kind,
        spbe_domain: preset.spbeDomain,
        review_cycle_months: preset.cycleMonths,
        tldr_summary: preset.tldrSummary,
        tldr_points: [...preset.tldrPoints],
      },
    }));
    setNotice(`Template "${preset.label}" diterapkan. Lanjutkan menyunting konten pada Langkah 1 & 2.`);
  };

  // Form Field Updater
  const setField = <K extends keyof KnowledgeDraft>(key: K, value: KnowledgeDraft[K]) => {
    setDraft((prev) => ({ ...prev, [key]: value }));
  };

  const handleTitleChange = (val: string) => {
    setDraft((prev) => ({
      ...prev,
      title: val,
      slug: creating ? slugify(val) : prev.slug,
      seo_title: prev.seo_title ? prev.seo_title : val,
    }));
  };

  const insertMedia = (selection: MediaSelection) => {
    setDraft((prev) => ({
      ...prev,
      body: `${prev.body}\n${mediaMarkdown(selection)}\n`,
    }));
  };

  // Form Submit: Create New or Save Revision
  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editable || busy) return;

    if (!draft.title.trim()) {
      setError("Judul artikel pengetahuan wajib diisi.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }
    if (!draft.slug.trim()) {
      setError("Slug URL artikel wajib diisi.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }
    if (!draft.body.trim()) {
      setError("Naskah artikel pengetahuan tidak boleh kosong.");
      errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }

    setBusy(true);
    setError("");
    setNotice("");

    const mediaUsages = mediaUsagesFromMarkdown(draft.body);
    const seoPayload: SEOFormValue = {
      ...emptySEOValue(draft.slug.trim()),
      seo_title: draft.seo_title.trim() || draft.title.trim(),
      meta_description: draft.seo_description.trim() || draft.summary.trim(),
      indexable: draft.indexable ? "true" : "false",
    };

    const passportPayload: KnowledgePassportInput = {
      ...draft.passport,
      tldr_points: draft.passport.tldr_points.map((p) => p.trim()).filter(Boolean),
    };

    try {
      if (creating || !selected) {
        const res = await createKnowledgeAction({
          title: draft.title.trim(),
          slug: draft.slug.trim(),
          summary: draft.summary.trim(),
          body: draft.body,
          seo: seoPayload,
          primary_node_id: draft.primary_node_id || undefined,
          media_usages: mediaUsages,
          passport: passportPayload,
        });

        if (!res.success) {
          throw new Error(res.error || "Gagal membuat artikel pengetahuan baru");
        }

        
        try { sessionStorage.removeItem(STORAGE_KEY); } catch { /* Ignore unavailable session storage. */ }
        setNotice("Artikel pengetahuan baru dan Paspor Pengetahuan berhasil disimpan.");
        await loadData();
        setActiveTab("catalog");
      } else {
        const res = await createKnowledgeRevisionAction(selected.id, {
          body: draft.body,
          expected_revision_no: selected.current_revision_no,
          seo: seoPayload,
          primary_node_id: draft.primary_node_id || undefined,
          media_usages: mediaUsages,
          passport: passportPayload,
        });

        if (!res.success) {
          throw new Error(res.error || "Gagal menyimpan revisi artikel pengetahuan");
        }

        setNotice("Revisi artikel pengetahuan dan Paspor Pengetahuan berhasil diperbarui.");
        await loadData();
        setActiveTab("catalog");
      }
    } catch (caught: any) {
      setError(caught?.message || "Terjadi kesalahan saat menyimpan artikel.");
      setTimeout(() => {
        errorRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
      }, 50);
    } finally {
      setBusy(false);
    }
  };

  // Status Transition Execution
  const openTransition = (item: KnowledgeArticleItem, status: KnowledgeArticleItem["status"]) => {
    if (busy || !knowledgeTransitions(item.status, roles).some((action) => action.status === status)) return;
    setSelected(item);
    setTargetTransition(status);
    setTransitionError("");
    setTransitionModalOpen(true);
  };

  const executeTransition = async (status: KnowledgeArticleItem["status"]) => {
    if (!selected || busy) return;
    if (!knowledgeTransitions(selected.status, roles).some((action) => action.status === status)) {
      setTransitionError("Transisi tidak tersedia untuk status dan kewenangan Anda saat ini. Perbarui data artikel.");
      return;
    }
    setBusy(true);
    setTransitionError("");

    try {
      const res = await transitionKnowledgeAction(selected.id, status);
      if (!res.success) {
        throw new Error(res.error || "Gagal mengubah status artikel");
      }
      setTransitionModalOpen(false);
      setTargetTransition(null);
      setNotice(`Status artikel berhasil diperbarui menjadi ${statusLabels[status]}.`);
      await loadData();
      setActiveTab("catalog");
    } catch (caught: any) {
      setTransitionError(caught?.message || "Gagal mengeksekusi perubahan status");
    } finally {
      setBusy(false);
    }
  };

  const isSessionError = /sesi|token|unauthorized|401|403|login|kedaluwarsa|konflik/i.test(error);

  return (
    <div className="admin-page space-y-6" data-cuba-page="knowledge">
      <ContentChangeRequestLink entityType="knowledge" entityId={selected?.id} />
      {/* Page Header */}
      <div className="admin-page-header border-b border-slate-200/70 dark:border-slate-800 pb-5">
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <p className="admin-kicker">Manajemen Konten & Pengetahuan</p>
            <h1 className="admin-page-title">Pusat Pengetahuan</h1>
            <p className="admin-page-copy">
              Kelola repositori artikel panduan, materi pembelajaran mandiri, revisi berkas, dan taksonomi hierarki.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2.5">
            <Link
              href="/dashboard/knowledge-hierarchy"
              className="admin-button-secondary !py-2.5 !px-4 shadow-sm font-bold text-xs"
            >
              <AdminIcon name="folder" className="h-4 w-4 mr-1.5" />
              Kelola Struktur
            </Link>
            {activeTab === "catalog" ? (
              <button
                type="button"
                onClick={handleCreateNew}
                className="admin-button !py-2.5 !px-4 shadow-sm font-bold text-xs flex items-center gap-1.5"
              >
                <AdminIcon name="plus" className="h-4 w-4 stroke-[2.5]" />
                Buat Artikel Baru
              </button>
            ) : (
              <button
                type="button"
                onClick={() => {
                  if (confirmLeave()) {
                    setActiveTab("catalog");
                  }
                }}
                className="admin-button-secondary !py-2.5 !px-4 shadow-sm font-bold text-xs flex items-center gap-1.5"
              >
                &larr; Kembali ke Katalog
              </button>
            )}
          </div>
        </div>
      </div>

      {loadError && (
        <div role="alert" className="rounded-xl border border-rose-300 bg-rose-50 p-4 text-sm text-rose-800 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">
          <p className="font-bold">Data pengetahuan belum dapat diperbarui</p>
          <p className="mt-1 break-words">{loadError}</p>
          <p className="mt-1">Angka dan daftar di bawah belum dapat dianggap sebagai data terkini. Periksa koneksi dan sesi login Anda.</p>
          <button type="button" disabled={loading} onClick={() => void loadData()} className="admin-button-secondary mt-3 text-xs">Coba Muat Ulang</button>
        </div>
      )}

      {/* Overview Metrics Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="admin-card p-4 border-l-4 border-l-sky-500 flex items-center justify-between">
          <div>
            <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
              Total Artikel
            </p>
            <h3 className="text-2xl font-black text-slate-900 dark:text-white mt-1">
              {metrics.total}
            </h3>
          </div>
          <div className="h-10 w-10 rounded-xl bg-sky-50 dark:bg-sky-950/60 text-sky-600 dark:text-sky-400 flex items-center justify-center">
            <AdminIcon name="knowledge" className="h-5 w-5" />
          </div>
        </div>

        <div className="admin-card p-4 border-l-4 border-l-emerald-500 flex items-center justify-between">
          <div>
            <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
              Artikel Terbit
            </p>
            <h3 className="text-2xl font-black text-slate-900 dark:text-white mt-1">
              {metrics.published}
            </h3>
          </div>
          <div className="h-10 w-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/60 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
            <AdminIcon name="check" className="h-5 w-5" />
          </div>
        </div>

        <div className="admin-card p-4 border-l-4 border-l-yellow-500 flex items-center justify-between">
          <div>
            <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
              Dalam Peninjauan
            </p>
            <h3 className="text-2xl font-black text-slate-900 dark:text-white mt-1">
              {metrics.inReview}
            </h3>
          </div>
          <div className="h-10 w-10 rounded-xl bg-yellow-50 dark:bg-yellow-950/60 text-yellow-600 dark:text-yellow-400 flex items-center justify-center">
            <AdminIcon name="clock" className="h-5 w-5" />
          </div>
        </div>

        <div className="admin-card p-4 border-l-4 border-l-slate-400 flex items-center justify-between">
          <div>
            <p className="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
              Draf Editorial
            </p>
            <h3 className="text-2xl font-black text-slate-900 dark:text-white mt-1">
              {metrics.drafts}
            </h3>
          </div>
          <div className="h-10 w-10 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center">
            <AdminIcon name="edit" className="h-5 w-5" />
          </div>
        </div>
      </div>

      {/* Global Alerts */}
      {notice && (
        <div className="rounded-xl border border-emerald-300 bg-emerald-50 p-4 text-xs font-bold text-emerald-800 dark:border-emerald-900/60 dark:bg-emerald-950/40 dark:text-emerald-300 flex items-center justify-between">
          <span>{notice}</span>
          <button type="button" onClick={() => setNotice("")} className="text-emerald-600 hover:text-emerald-800">
            &times;
          </button>
        </div>
      )}

      {/* Workspace Tabs Navigation Bar */}
      <div className="flex items-center gap-2 border-b border-slate-200 dark:border-slate-800">
        <button
          type="button"
          onClick={() => {
            if (activeTab === "workspace" && !confirmLeave()) return;
            setActiveTab("catalog");
          }}
          className={`px-4 py-2.5 text-xs font-bold border-b-2 transition -mb-px flex items-center gap-2 ${
            activeTab === "catalog"
              ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
              : "border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200"
          }`}
        >
          <AdminIcon name="grid" className="h-4 w-4" />
          Katalog Pengetahuan ({articles.length})
        </button>
        <button
          type="button"
          onClick={() => {
            if (!selected && !creating) handleCreateNew();
            else setActiveTab("workspace");
          }}
          className={`px-4 py-2.5 text-xs font-bold border-b-2 transition -mb-px flex items-center gap-2 ${
            activeTab === "workspace"
              ? "border-sky-600 text-sky-600 dark:border-sky-400 dark:text-sky-400"
              : "border-transparent text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200"
          }`}
        >
          <AdminIcon name="edit" className="h-4 w-4" />
          {creating ? "Workspace: Buat Artikel Baru" : selected ? `Workspace: ${selected.title}` : "Workspace Editor"}
        </button>
      </div>

      {/* Tab 1: Catalog Directory Table */}
      {activeTab === "catalog" && (
        <div className="space-y-4">
          <AdminDataTable
            title="Direktori Artikel Pengetahuan"
            description="Daftar materi pengetahuan terkurasi lengkap dengan nomor revisi dan status publikasi."
            itemCount={filteredArticles.length}
            headers={tableHeaders}
            searchQuery={query}
            onSearchChange={(q) => {
              setQuery(q);
              setPage(1);
            }}
            sortKey={sortKey}
            sortScope="page"
            searchScope="page"
            sortDirection={sortDirection}
            onSortChange={(key) => {
              if (sortKey === key) {
                setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
              } else {
                setSortKey(key);
                setSortDirection("asc");
              }
              setPage(1);
            }}
            page={page}
            pageSize={pageSize}
            total={serverTotal}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
            pageSizeOptions={[10, 20, 50]}
            actions={
              <div className="flex items-center gap-2 w-full sm:w-auto">
                <CubaSelect2
                  value={statusFilter}
                  onChange={(val) => {
                    setStatusFilter(val);
                    setPage(1);
                  }}
                  options={[
                    { value: "all", label: "Semua Status" },
                    { value: "draft", label: "Draf" },
                    { value: "in_review", label: "Peninjauan" },
                    { value: "approved", label: "Disetujui" },
                    { value: "published", label: "Terbit" },
                    { value: "rejected", label: "Perlu Revisi" },
                    { value: "archived", label: "Diarsipkan" },
                  ]}
                  placeholder="Filter Status..."
                  searchable={false}
                  className="w-44"
                />
              </div>
            }
            emptyState="Tidak ada artikel pengetahuan yang cocok dengan filter atau kata kunci pencarian."
          >
            {paginatedArticles.map((item) => (
              <tr
                key={item.id}
                className="group border-b border-slate-100 hover:bg-slate-50/70 dark:border-slate-800 dark:hover:bg-slate-800/40 transition"
              >
                {/* Title & Slug */}
                <td className="py-3.5 px-4">
                  <div className="flex flex-col min-w-0 pr-4">
                    <button
                      type="button"
                      onClick={() => handleEdit(item)}
                      className="text-left font-bold text-xs text-slate-900 hover:text-sky-600 dark:text-white dark:hover:text-sky-400 truncate"
                    >
                      {item.title}
                    </button>
                    <span className="font-mono text-[10px] text-slate-400 dark:text-slate-500 truncate mt-0.5">
                      /{item.slug}
                    </span>
                  </div>
                </td>

                {/* Status Badge */}
                <td className="py-3.5 px-4 text-center">
                  <span
                    className={`inline-block px-2.5 py-1 rounded-full text-[10px] font-extrabold uppercase tracking-wider ${
                      statusBadgeClasses[item.status] || "cuba-badge-neutral"
                    }`}
                  >
                    {statusLabels[item.status] || item.status}
                  </span>
                </td>

                {/* Versions */}
                <td className="py-3.5 px-4 text-center text-xs">
                  <span className="font-bold text-slate-800 dark:text-slate-200">
                    Rev. {item.current_revision_no}
                  </span>
                  {item.published_revision_no ? (
                    <span className="text-[10px] text-emerald-600 dark:text-emerald-400 block font-semibold">
                      (Terbit: r.{item.published_revision_no})
                    </span>
                  ) : (
                    <span className="text-[10px] text-slate-400 block">
                      (Belum pernah rilis)
                    </span>
                  )}
                </td>

                {/* Last Updated */}
                <td className="py-3.5 px-4 text-center text-xs text-slate-500 dark:text-slate-400 font-mono">
                  {item.updated_at
                    ? new Date(item.updated_at).toLocaleDateString("id-ID", {
                        day: "2-digit",
                        month: "short",
                        year: "numeric",
                      })
                    : "-"}
                </td>

                {/* Actions */}
                <td className="py-3.5 px-4 text-right">
                  <div className="flex items-center justify-end gap-1.5">
                    <button
                      type="button"
                      onClick={() => handleEdit(item)}
                      className="admin-button-secondary !py-1.5 !px-2.5 text-xs font-bold"
                    >
                      Sunting
                    </button>
                    {knowledgeTransitions(item.status, roles).slice(0, 1).map((action) => (
                      <button
                        key={action.status}
                        type="button"
                        disabled={busy}
                        onClick={() => openTransition(item, action.status)}
                        className="admin-button-secondary !py-1.5 !px-2.5 text-xs font-bold"
                      >
                        {action.label}
                      </button>
                    ))}
                  </div>
                </td>
              </tr>
            ))}
          </AdminDataTable>
        </div>
      )}

      {/* Tab 2: Workspace Editor */}
      {activeTab === "workspace" && (
        <form onSubmit={handleSubmit} className="space-y-6">
          <KnowledgeWizardHeader
            currentStep={wizardStep}
            onSelectStep={setWizardStep}
            editable={editable}
            creating={creating}
            onApplyTemplate={applyTemplate}
          />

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

          {/* Section 1: Informasi Pokok Artikel */}
          <div className={`admin-card p-6 space-y-4 ${wizardStep !== 1 ? "hidden" : ""}`}>
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  1. Informasi Pokok & Topik Hierarki
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Judul, slug unik URL, ringkasan, dan pengelompokan node struktur pengetahuan.
                </p>
              </div>
              {selected && (
                <span
                  className={`px-2.5 py-1 rounded-full text-[10px] font-extrabold uppercase tracking-wider ${
                    statusBadgeClasses[selected.status] || "cuba-badge-neutral"
                  }`}
                >
                  {statusLabels[selected.status] || selected.status}
                </span>
              )}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="space-y-1 md:col-span-2">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Judul Artikel Pengetahuan <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  required
                  value={draft.title}
                  disabled={!editable}
                  onChange={(e) => handleTitleChange(e.target.value)}
                  placeholder="Contoh: Tata Kelola Keamanan Informasi dan Manajemen Risiko SPBE"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Slug URL <span className="text-rose-500">*</span>
                </label>
                <input
                  type="text"
                  required
                  value={draft.slug}
                  disabled={!creating}
                  onChange={(e) => setField("slug", slugify(e.target.value))}
                  placeholder="tata-kelola-keamanan-informasi"
                  className="w-full rounded-xl border border-slate-300 bg-slate-50 px-3.5 py-2 font-mono text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Struktur Pengetahuan (Node Induk Hierarki)
                </label>
                <CubaSelect2
                  value={draft.primary_node_id}
                  onChange={(val) => setField("primary_node_id", val)}
                  options={nodeOptions}
                  placeholder="Pilih Node Struktur Pengetahuan..."
                  searchable={true}
                  disabled={!editable}
                />
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Ringkasan Eksekutif (Excerpt)
                </label>
                <textarea
                  rows={2}
                  value={draft.summary}
                  disabled={!editable}
                  onChange={(e) => setField("summary", e.target.value)}
                  placeholder="Ringkasan singkat materi untuk tampilan kartu katalog dan pratinjau hasil pencarian..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>

          {/* Section 2: Naskah & Konten Markdown */}
          <div className={`admin-card p-6 space-y-4 ${wizardStep !== 2 ? "hidden" : ""}`}>
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3 flex items-center justify-between">
              <div>
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  2. Naskah & Materi Pembelajaran
                </h2>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Susun konten menggunakan format Markdown, sertakan visual dan referensi dokumen pendukung.
                </p>
              </div>
              <MediaPicker
                buttonLabel="Sisipkan Berkas Media"
                onSelect={insertMedia}
              />
            </div>

            <div className="space-y-2">
              <CubaMarkdownEditor
                id="knowledge-body-editor"
                value={draft.body}
                onChange={(val) => setField("body", val)}
                rows={16}
                placeholder="Tulis naskah materi pengetahuan di sini menggunakan format Markdown..."
                disabled={!editable}
              />
            </div>
          </div>

          {/* Section 3: Paspor Pengetahuan, KIP/PDP Shield & SEO */}
          <div className={`space-y-6 ${wizardStep !== 3 ? "hidden" : ""}`}>
            <KnowledgePassportAndShieldPanel
              passport={draft.passport}
              onChange={(nextPassport) => setField("passport", nextPassport)}
              title={draft.title}
              summary={draft.summary}
              body={draft.body}
              editable={editable}
            />

          <div className="admin-card p-6 space-y-4">
            <div className="border-b border-slate-100 dark:border-slate-800 pb-3">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                3. Metadata Pencarian &amp; SEO
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                Optimalkan keterlihatan artikel pada mesin pencari dan penelusuran internal platform.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="space-y-1">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Judul SEO (Meta Title)
                </label>
                <input
                  type="text"
                  value={draft.seo_title}
                  disabled={!editable}
                  onChange={(e) => setField("seo_title", e.target.value)}
                  placeholder="Default sama dengan judul artikel"
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>

              <div className="space-y-1">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Indeks Mesin Pencari
                </label>
                <label className="flex items-center gap-2 mt-2 text-xs font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={draft.indexable}
                    disabled={!editable}
                    onChange={(e) => setField("indexable", e.target.checked)}
                    className="rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                  />
                  Izinkan artikel ini diindeks oleh mesin pencari publik (robots: index, follow)
                </label>
              </div>

              <div className="space-y-1 md:col-span-2">
                <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Deskripsi SEO (Meta Description)
                </label>
                <textarea
                  rows={2}
                  value={draft.seo_description}
                  disabled={!editable}
                  onChange={(e) => setField("seo_description", e.target.value)}
                  placeholder="Ringkasan penjelasan naskah untuk cuplikan mesin pencari..."
                  className="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2 text-xs text-slate-900 shadow-sm focus:border-sky-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
                />
              </div>
            </div>
          </div>
          </div>

          {/* Sticky Actions Footer Bar */}
          <div className="admin-card p-4 flex flex-col sm:flex-row items-center justify-between gap-4 sticky bottom-4 z-10 shadow-lg border-sky-100 dark:border-sky-950/60">
            <div className="flex flex-wrap items-center gap-3">
              <button
                type="button"
                onClick={() => setActiveTab("catalog")}
                className="admin-button-secondary text-xs"
              >
                Kembali ke Katalog
              </button>

              {wizardStep > 1 && (
                <button
                  type="button"
                  onClick={() => setWizardStep((wizardStep - 1) as 1 | 2 | 3)}
                  className="admin-button-secondary text-xs"
                >
                  ← Langkah Sebelumnya
                </button>
              )}
              {wizardStep < 3 && (
                <button
                  type="button"
                  onClick={() => setWizardStep((wizardStep + 1) as 1 | 2 | 3)}
                  className="admin-button-secondary text-xs font-bold border-sky-300 text-sky-700 dark:border-sky-700 dark:text-sky-300"
                >
                  Lanjut ke Langkah {wizardStep + 1} →
                </button>
              )}

              {selected && (
                <div className="flex flex-wrap items-center gap-1.5 border-l border-slate-200 dark:border-slate-800 pl-3">
                  {knowledgeTransitions(selected.status, roles).map((action) => (
                    <button
                      key={action.status}
                      type="button"
                      disabled={busy}
                      onClick={() => openTransition(selected, action.status)}
                      className="admin-button-secondary text-xs"
                    >
                      {action.label}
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
                  {busy
                    ? "Menyimpan..."
                    : selected
                    ? "Simpan & Buat Revisi Baru"
                    : "Simpan Draf Artikel"}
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
              role="dialog"
              aria-modal="true"
              aria-labelledby="knowledge-transition-title"
              aria-busy={busy}
              className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-2xl dark:border-slate-700 dark:bg-slate-900 animate-in fade-in zoom-in-95 duration-150"
              onClick={(e) => e.stopPropagation()}
            >
              <div className="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
                <h3 id="knowledge-transition-title" className="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                  <AdminIcon name="clock" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                  Konfirmasi Transisi Status
                </h3>
                <button
                  type="button"
                  disabled={busy}
                  aria-label="Tutup konfirmasi transisi status"
                  onClick={() => setTransitionModalOpen(false)}
                  className="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
                >
                  <AdminIcon name="close" className="h-4 w-4" />
                </button>
              </div>

              <div className="py-4 space-y-3 text-xs text-slate-600 dark:text-slate-300">
                <p>
                  Anda akan mengubah status artikel{" "}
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
                  Tindakan ini akan mempengaruhi keterlihatan materi bagi pembelajar di Web Publik.
                </p>
                <KnowledgeTransitionFeedback error={transitionError} />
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
