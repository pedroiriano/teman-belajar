export const contentChangeModules = {
  training_program: "Program Pelatihan", learning_path: "Jalur Belajar", microlearning: "Pembelajaran Singkat",
  webinar: "Webinar & Live", knowledge: "Pusat Pengetahuan", news: "Berita", announcement: "Pengumuman",
  faq: "FAQ", media_collection: "Galeri Media", banner: "Banner", taxonomy_category: "Kategori",
  taxonomy_tag: "Tag", knowledge_node: "Hierarki Pengetahuan", media_asset: "Media", platform_config: "Versi Konfigurasi Platform",
} as const;
export type ContentChangeType = keyof typeof contentChangeModules;
export const contentChangeStatuses = { pending: "Menunggu keputusan", approved: "Disetujui · belum diterapkan", rejected: "Ditolak", completed: "Selesai diterapkan", cancelled: "Dibatalkan" } as const;
export type ContentChangeStatus = keyof typeof contentChangeStatuses;
export type ContentChangeRequest = { id: string; entity_type: ContentChangeType; entity_id: string; content_title: string; requested_fields: string; proposed_change: string; reason: string; requester_subject: string; requester_name: string; status: ContentChangeStatus; version: number; created_at: string; updated_at: string };
export type ContentChangeEvent = { action: ContentChangeStatus; actor_name: string; note: string; created_at: string };
export type ContentChangePage = { data: ContentChangeRequest[]; page: number; page_size: number; total: number; total_pages: number; can_decide: boolean; viewer_subject: string };

export const contentChangeManagementPaths: Record<ContentChangeType,string> = { training_program:"/dashboard/training-programs", learning_path:"/dashboard/learning-paths", microlearning:"/dashboard/microlearning", webinar:"/dashboard/webinars", knowledge:"/dashboard/knowledge", news:"/dashboard/news", announcement:"/dashboard/announcements", faq:"/dashboard/faqs", media_collection:"/dashboard/media-gallery", banner:"/dashboard/banners", taxonomy_category:"/dashboard/taxonomy", taxonomy_tag:"/dashboard/taxonomy", knowledge_node:"/dashboard/knowledge-hierarchy", media_asset:"/dashboard/media", platform_config:"/dashboard/platform-configuration" };
