"use client";

/* eslint-disable @next/next/no-img-element -- Preview URLs are authenticated BFF resources discovered at runtime. */

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { AdminIcon } from "@/components/admin-icon";
import { PdfViewerModal } from "@/components/media/pdf-viewer-modal";
import { useUnsavedChangesGuard } from "@/hooks/use-unsaved-changes-guard";

type MediaAsset = {
  id: string;
  display_filename?: string | null;
  original_filename?: string | null;
  detected_mime_type: string;
  size_bytes: number;
  title?: string | null;
  alt_text?: string | null;
  caption?: string | null;
  status: string;
  created_at: string;
};

type MediaUsageDetail = {
  entity_type: string;
  entity_id: string;
  entity_title: string;
  usage_role: string;
};

type UsagesSummary = {
  is_in_use: boolean;
  usage_count: number;
  usages: MediaUsageDetail[];
};

function getEntityTypeName(type: string): string {
  switch (type) {
    case "news":
      return "Berita";
    case "announcement":
      return "Pengumuman";
    case "knowledge_revision":
      return "Materi Pengetahuan";
    case "faq_item":
      return "Pusat Bantuan (FAQ)";
    case "microlearning":
      return "Microlearning";
    case "media_collection":
      return "Galeri Media";
    case "platform_config":
      return "Konfigurasi Platform";
    case "hero_banner":
      return "Hero Banner";
    default:
      return type;
  }
}

function getUsageRoleName(role: string): string {
  switch (role) {
    case "featured":
      return "Gambar Utama";
    case "inline":
      return "Sisipan Konten";
    case "thumbnail":
      return "Thumbnail";
    case "gallery_item":
      return "Item Galeri";
    case "hero_image":
      return "Gambar Banner";
    case "logo":
      return "Logo Platform";
    case "banner":
      return "Banner Platform";
    case "seo_social":
      return "Sosial SEO";
    default:
      return role;
  }
}

function getEntityLink(type: string): string | null {
  switch (type) {
    case "news":
      return "/dashboard/news";
    case "announcement":
      return "/dashboard/announcements";
    case "knowledge_revision":
      return "/dashboard/knowledge";
    case "faq_item":
      return "/dashboard/faqs";
    case "microlearning":
      return "/dashboard/microlearning";
    case "media_collection":
      return "/dashboard/gallery";
    case "platform_config":
      return "/dashboard/platform-config";
    case "hero_banner":
      return "/dashboard/banners";
    default:
      return null;
  }
}

export default function MediaDetailPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [asset, setAsset] = useState<MediaAsset | null>(null);
  const [displayFilename, setDisplayFilename] = useState("");
  const [title, setTitle] = useState("");
  const [altText, setAltText] = useState("");
  const [caption, setCaption] = useState("");
  const [canManage, setCanManage] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const [usagesSummary, setUsagesSummary] = useState<UsagesSummary | null>(null);
  const [usagesLoading, setUsagesLoading] = useState(true);
  const [archiveModalOpen, setArchiveModalOpen] = useState(false);
  const [pdfModalOpen, setPdfModalOpen] = useState(false);

  const isDirty = Boolean(
    asset &&
      !saving &&
      (displayFilename !== (asset.display_filename || asset.original_filename || "") ||
        title !== (asset.title || "") ||
        altText !== (asset.alt_text || "") ||
        caption !== (asset.caption || ""))
  );

  const { confirmLeave } = useUnsavedChangesGuard({
    isDirty,
    message: "Perubahan metadata media belum disimpan. Tinggalkan halaman ini?",
  });

  useEffect(() => {
    const controller = new AbortController();
    const load = async () => {
      try {
        const [response, sessionResponse, usagesResponse] = await Promise.all([
          fetch(`/api/bff/media/${id}`, { signal: controller.signal }),
          fetch("/api/auth/session", { signal: controller.signal }),
          fetch(`/api/bff/media/${id}/usages`, { signal: controller.signal }),
        ]);
        if (!response.ok) throw new Error("Detail media belum dapat dimuat");
        const payload = await response.json();
        const data = payload.data || payload;
        const session = await sessionResponse.json().catch(() => ({}));
        const roles = Array.isArray(session.roles) ? session.roles : [];
        setCanManage(
          roles.some((role: string) =>
            ["Portal Administrator", "Content Editor"].includes(role)
          )
        );
        setAsset(data);
        setDisplayFilename(data.display_filename || data.original_filename || "");
        setTitle(data.title || "");
        setAltText(data.alt_text || "");
        setCaption(data.caption || "");

        if (usagesResponse.ok) {
          const uPayload = await usagesResponse.json();
          setUsagesSummary(uPayload.data || uPayload);
        }
      } catch (caught) {
        if (!controller.signal.aborted) {
          setError(caught instanceof Error ? caught.message : "Detail media belum dapat dimuat");
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
          setUsagesLoading(false);
        }
      }
    };
    void load();
    return () => controller.abort();
  }, [id]);

  const save = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!canManage) return;
    setSaving(true);
    setError("");
    try {
      const response = await fetch(`/api/bff/media/${id}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          display_filename: displayFilename,
          title,
          alt_text: altText,
          caption,
        }),
      });
      const payload = await response.json().catch(() => ({}));
      if (!response.ok) {
        throw new Error(payload.detail || "Metadata media belum dapat disimpan");
      }
      setAsset(payload.data);
      setDisplayFilename(payload.data.display_filename || payload.data.original_filename || "");
      setTitle(payload.data.title || "");
      setAltText(payload.data.alt_text || "");
      setCaption(payload.data.caption || "");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "Metadata media belum dapat disimpan");
    } finally {
      setSaving(false);
    }
  };

  const executeArchive = async () => {
    setSaving(true);
    setError("");
    try {
      const response = await fetch(`/api/bff/media/${id}/archive`, { method: "POST" });
      const payload = await response.json().catch(() => ({}));
      if (!response.ok) {
        if (response.status === 409) {
          throw new Error(
            payload.detail ||
              "Media tidak dapat diarsipkan karena masih digunakan oleh konten aktif."
          );
        }
        throw new Error(payload.detail || "Media belum dapat diarsipkan");
      }
      setArchiveModalOpen(false);
      router.push("/dashboard/media");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "Media belum dapat diarsipkan");
      setArchiveModalOpen(false);
      setSaving(false);
    }
  };

  if (loading)
    return (
      <div className="admin-card animate-pulse p-8">
        <div className="h-7 w-52 rounded bg-slate-100 dark:bg-slate-800" />
        <div className="mt-5 h-72 rounded-xl bg-slate-100 dark:bg-slate-800" />
      </div>
    );

  if (!asset)
    return (
      <div className="admin-card mx-auto max-w-xl p-8 text-center" role="alert">
        <h1 className="text-xl font-black text-slate-900 dark:text-white">Media tidak tersedia</h1>
        <p className="mt-3 text-sm text-slate-500">{error}</p>
        <Link href="/dashboard/media" className="admin-button mt-6">
          Kembali
        </Link>
      </div>
    );

  return (
    <div className="admin-page max-w-6xl">
      <div className="admin-page-header">
        <div>
          <Link
            href="/dashboard/media"
            onClick={(e) => {
              if (!confirmLeave()) {
                e.preventDefault();
              }
            }}
            className="text-sm font-bold text-sky-700 dark:text-sky-400"
          >
            ← Kembali ke Pustaka Media
          </Link>
          <p className="admin-kicker mt-5">Detail aset</p>
          <h1 className="admin-page-title">{canManage ? "Kelola media" : "Detail media"}</h1>
          <p className="admin-page-copy">
            Nama tampilan dapat diubah tanpa memindahkan penyimpanan objek atau mengubah nama asli.
          </p>
        </div>
        <span
          className={`cuba-badge ${
            asset.status === "active"
              ? "cuba-badge-success"
              : asset.status === "archived"
              ? "cuba-badge-neutral"
              : "cuba-badge-neutral"
          }`}
        >
          {asset.status === "active"
            ? "Aktif"
            : asset.status === "archived"
            ? "Diarsipkan"
            : asset.status}
        </span>
      </div>

      <div className="grid gap-7 lg:grid-cols-[.85fr_1.15fr]">
        <div className="space-y-6">
          <section className="admin-card overflow-hidden">
            <div className="flex aspect-square items-center justify-center bg-slate-100 dark:bg-slate-800/60 border-b border-slate-200 dark:border-slate-800">
              {asset.detected_mime_type.startsWith("image/") ? (
                <img
                  src={`/api/bff/media/${asset.id}/content`}
                  alt={altText || "Pratinjau media"}
                  className="h-full w-full object-contain"
                />
              ) : asset.detected_mime_type === "application/pdf" ? (
                <div className="flex flex-col items-center justify-center gap-3 p-6 text-center">
                  <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-sky-100 dark:bg-sky-950/60 text-sky-600 dark:text-sky-400 shadow-sm">
                    <AdminIcon name="file" className="h-8 w-8 stroke-[2]" />
                  </div>
                  <div>
                    <span className="cuba-badge cuba-badge-primary text-[10px] uppercase font-bold">
                      Dokumen PDF
                    </span>
                  </div>
                  <button
                    type="button"
                    onClick={() => setPdfModalOpen(true)}
                    className="admin-button-primary text-xs py-2 px-4 inline-flex items-center gap-2 shadow-sm"
                  >
                    <AdminIcon name="eye" className="h-4 w-4" />
                    <span>Lihat Pratinjau Dokumen PDF</span>
                  </button>
                </div>
              ) : (
                <AdminIcon name="file" className="h-16 w-16 text-slate-300 dark:text-slate-600 stroke-[1.5]" />
              )}
            </div>
            <div className="space-y-2 p-5 text-xs text-slate-500 dark:text-slate-400">
              <p className="truncate font-bold text-slate-800 dark:text-slate-200 text-sm">
                {asset.display_filename || asset.original_filename}
              </p>
              <p>Nama asli: {asset.original_filename || "Tidak tersedia"}</p>
              <p>Tipe MIME: {asset.detected_mime_type}</p>
              <p>Ukuran: {new Intl.NumberFormat("id-ID").format(asset.size_bytes)} byte</p>
              {asset.detected_mime_type === "application/pdf" && (
                <div className="pt-2">
                  <button
                    type="button"
                    onClick={() => setPdfModalOpen(true)}
                    className="admin-button-primary w-full text-xs py-2 px-3 flex items-center justify-center gap-2"
                  >
                    <AdminIcon name="eye" className="h-4 w-4" />
                    <span>Buka Pratinjau PDF</span>
                  </button>
                </div>
              )}
            </div>
          </section>

          {/* Relasi Penggunaan & Proteksi Media */}
          <section className="admin-card p-5 space-y-4">
            <div className="flex items-center justify-between border-b border-slate-100 pb-3 dark:border-slate-800">
              <h2 className="font-bold text-slate-900 dark:text-white text-sm flex items-center gap-2">
                <AdminIcon name="lock" className="h-4 w-4 text-sky-600 dark:text-sky-400" />
                Keterkaitan Konten
              </h2>
              {usagesLoading ? (
                <span className="text-xs text-slate-400">Memeriksa…</span>
              ) : usagesSummary?.is_in_use ? (
                <span className="cuba-badge cuba-badge-danger text-xs">
                  {usagesSummary.usage_count} Konten Terhubung
                </span>
              ) : (
                <span className="cuba-badge cuba-badge-success text-xs">
                  Aman Diarsipkan
                </span>
              )}
            </div>

            {usagesLoading ? (
              <div className="animate-pulse space-y-2 py-2">
                <div className="h-4 w-3/4 rounded bg-slate-100 dark:bg-slate-800" />
                <div className="h-4 w-1/2 rounded bg-slate-100 dark:bg-slate-800" />
              </div>
            ) : usagesSummary?.is_in_use ? (
              <div className="space-y-3">
                <p className="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
                  Berkas ini diproteksi dari pengarsipan atau penghapusan karena terhubung dengan modul konten aktif (Aturan Tata Kelola Rule 9A).
                </p>
                <div className="space-y-2 max-h-60 overflow-y-auto">
                  {usagesSummary.usages.map((item, idx) => {
                    const link = getEntityLink(item.entity_type);
                    return (
                      <div
                        key={idx}
                        className="rounded-lg border border-slate-100 p-3 text-xs dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/40 space-y-1"
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="cuba-badge cuba-badge-primary text-[10px]">
                            {getEntityTypeName(item.entity_type)}
                          </span>
                          <span className="cuba-badge cuba-badge-neutral text-[10px]">
                            {getUsageRoleName(item.usage_role)}
                          </span>
                        </div>
                        <p className="font-semibold text-slate-800 dark:text-slate-200 line-clamp-1">
                          {item.entity_title}
                        </p>
                        {link && (
                          <div className="pt-1">
                            <Link
                              href={link}
                              className="text-[11px] font-semibold text-sky-700 dark:text-sky-400 hover:underline"
                            >
                              Buka Modul Terkait →
                            </Link>
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              </div>
            ) : (
              <div className="rounded-lg border border-slate-100 p-3 text-xs dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/40 text-slate-600 dark:text-slate-400 space-y-1">
                <p className="font-semibold text-slate-800 dark:text-slate-200">
                  Tidak ada keterkaitan aktif
                </p>
                <p>
                  Berkas ini tidak digunakan dalam artikel, berita, pengumuman, maupun konfigurasi platform. Aman untuk diarsipkan bila tidak lagi diperlukan.
                </p>
              </div>
            )}
          </section>
        </div>

        <form onSubmit={save} className="admin-form-card">
          <div className="admin-form-header flex items-center justify-between">
            <div>
              <h2 className="font-black text-slate-900 dark:text-white">Metadata media</h2>
              <p className="mt-1 text-xs text-slate-500">
                Peninjau memiliki akses baca; Administrator dan Editor dapat mengubah metadata.
              </p>
            </div>
            {isDirty && (
              <span className="cuba-badge cuba-badge-primary text-[11px]">
                Draf Belum Disimpan
              </span>
            )}
          </div>
          <div className="admin-form-body space-y-5">
            {error && (
              <div className="admin-alert-error" role="alert">
                {error}
              </div>
            )}
            <div>
              <label htmlFor="media-filename" className="admin-label">
                Nama tampilan berkas
              </label>
              <input
                id="media-filename"
                value={displayFilename}
                disabled={!canManage}
                onChange={(event) => setDisplayFilename(event.target.value)}
                className="admin-input"
              />
              <p className="mt-2 text-xs text-slate-500">
                Ekstensi harus tetap cocok dengan MIME terdeteksi.
              </p>
            </div>
            <div>
              <label htmlFor="media-title" className="admin-label">
                Judul
              </label>
              <input
                id="media-title"
                value={title}
                disabled={!canManage}
                onChange={(event) => setTitle(event.target.value)}
                className="admin-input"
              />
            </div>
            <div>
              <label htmlFor="media-alt" className="admin-label">
                Teks alternatif
              </label>
              <textarea
                id="media-alt"
                rows={3}
                value={altText}
                disabled={!canManage}
                onChange={(event) => setAltText(event.target.value)}
                className="admin-input"
                aria-describedby="media-alt-help"
              />
              <p id="media-alt-help" className="mt-2 text-xs text-slate-500">
                Jelaskan informasi visual penting bagi pengguna pembaca layar.
              </p>
            </div>
            <div>
              <label htmlFor="media-caption" className="admin-label">
                Keterangan
              </label>
              <textarea
                id="media-caption"
                rows={3}
                value={caption}
                disabled={!canManage}
                onChange={(event) => setCaption(event.target.value)}
                className="admin-input"
              />
            </div>
          </div>
          {canManage && (
            <div className="admin-form-footer flex justify-between items-center">
              <button
                type="button"
                onClick={() => setArchiveModalOpen(true)}
                disabled={saving || asset.status !== "active"}
                className={`admin-button-secondary ${
                  usagesSummary?.is_in_use
                    ? "!text-slate-500 hover:!border-slate-300"
                    : "!text-rose-700 hover:!border-rose-300"
                }`}
                title={
                  usagesSummary?.is_in_use
                    ? "Media sedang digunakan dan diproteksi dari pengarsipan"
                    : "Arsipkan media"
                }
              >
                {usagesSummary?.is_in_use ? (
                  <span className="flex items-center gap-1.5">
                    <AdminIcon name="lock" className="h-4 w-4 text-slate-500" />
                    Arsipkan (Diproteksi)
                  </span>
                ) : (
                  "Arsipkan"
                )}
              </button>
              <button type="submit" disabled={saving} className="admin-button">
                {saving ? "Menyimpan…" : "Simpan metadata"}
              </button>
            </div>
          )}
        </form>
      </div>

      {/* Modal Proteksi / Konfirmasi Pengarsipan */}
      {archiveModalOpen && (
        <div
          className="admin-modal-overlay"
          role="dialog"
          aria-modal="true"
          aria-labelledby="archive-modal-title"
        >
          <div className="admin-card w-full max-w-lg p-6 space-y-5 shadow-2xl animate-in fade-in zoom-in-95 duration-150">
            <div className="flex items-start justify-between">
              <div className="flex items-center gap-3">
                <div
                  className={`flex h-10 w-10 items-center justify-center rounded-xl ${
                    usagesSummary?.is_in_use
                      ? "bg-rose-100 dark:bg-rose-950/60 text-rose-700 dark:text-rose-400"
                      : "bg-sky-100 dark:bg-sky-950/60 text-sky-700 dark:text-sky-400"
                  }`}
                >
                  <AdminIcon
                    name={usagesSummary?.is_in_use ? "lock" : "trash"}
                    className="h-5 w-5"
                  />
                </div>
                <div>
                  <h3
                    id="archive-modal-title"
                    className="text-base font-black text-slate-900 dark:text-white"
                  >
                    {usagesSummary?.is_in_use
                      ? "Pengarsipan Media Diproteksi"
                      : "Konfirmasi Pengarsipan Media"}
                  </h3>
                  <p className="text-xs text-slate-500">
                    {usagesSummary?.is_in_use
                      ? "Aturan Tata Kelola Media (Rule 9A)"
                      : "Tindakan pengarsipan aset"}
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => setArchiveModalOpen(false)}
                className="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
                aria-label="Tutup modal"
              >
                <AdminIcon name="close" className="h-5 w-5" />
              </button>
            </div>

            {usagesSummary?.is_in_use ? (
              <div className="space-y-4 text-sm text-slate-600 dark:text-slate-300">
                <p>
                  Berkas <span className="font-bold text-slate-900 dark:text-white">{asset.display_filename || asset.original_filename}</span> tidak dapat diarsipkan karena masih digunakan oleh{" "}
                  <strong className="text-rose-700 dark:text-rose-400">{usagesSummary.usage_count} konten aktif</strong>:
                </p>
                <div className="max-h-48 overflow-y-auto space-y-2 rounded-lg border border-slate-200 p-3 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50">
                  {usagesSummary.usages.map((u, i) => (
                    <div key={i} className="flex items-center justify-between text-xs py-1 border-b border-slate-100 dark:border-slate-800/80 last:border-0">
                      <span className="font-semibold text-slate-800 dark:text-slate-200 truncate max-w-[240px]">
                        {u.entity_title}
                      </span>
                      <span className="cuba-badge cuba-badge-neutral text-[10px]">
                        {getEntityTypeName(u.entity_type)}
                      </span>
                    </div>
                  ))}
                </div>
                <p className="text-xs text-slate-500 leading-relaxed">
                  Untuk melindungi pengalaman pengguna dan mencegah terjadinya tautan rusak (broken link), silakan lepaskan berkas ini dari konten terkait di atas sebelum mengarsipkan.
                </p>
                <div className="flex justify-end pt-2">
                  <button
                    type="button"
                    onClick={() => setArchiveModalOpen(false)}
                    className="admin-button"
                  >
                    Mengerti
                  </button>
                </div>
              </div>
            ) : (
              <div className="space-y-4 text-sm text-slate-600 dark:text-slate-300">
                <p>
                  Apakah Anda yakin ingin mengarsipkan berkas{" "}
                  <span className="font-bold text-slate-900 dark:text-white">
                    {asset.display_filename || asset.original_filename}
                  </span>
                  ?
                </p>
                <p className="text-xs text-slate-500 leading-relaxed">
                  Berkas yang diarsipkan tidak akan lagi muncul di pemilih media publik. Tindakan ini aman karena berkas tidak terhubung ke konten mana pun.
                </p>
                <div className="flex justify-end gap-3 pt-2">
                  <button
                    type="button"
                    onClick={() => setArchiveModalOpen(false)}
                    disabled={saving}
                    className="admin-button-secondary"
                  >
                    Batal
                  </button>
                  <button
                    type="button"
                    onClick={executeArchive}
                    disabled={saving}
                    className="admin-button !bg-rose-600 hover:!bg-rose-700 !text-white"
                  >
                    {saving ? "Mengarsipkan…" : "Ya, Arsipkan Media"}
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      )}

      <PdfViewerModal
        isOpen={pdfModalOpen}
        assetId={asset.id}
        filename={displayFilename || asset.original_filename}
        onClose={() => setPdfModalOpen(false)}
      />
    </div>
  );
}

