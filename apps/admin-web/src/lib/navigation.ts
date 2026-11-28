import type { AdminIconName } from "@/components/admin-icon";

export interface NavigationItem {
  id: string;
  href?: string;
  label: string;
  icon: AdminIconName;
  badge?: string;
  disabled?: boolean;
  requiredRole?: string;
  requiredAnyRole?: string[];
}

export interface NavigationGroup {
  id: string;
  label: string;
  items: NavigationItem[];
}

export const navigationGroups: NavigationGroup[] = [
  {
    id: "workspace",
    label: "Ruang Kerja & Operasional",
    items: [
      { id: "dashboard", href: "/dashboard", label: "Ringkasan", icon: "dashboard" },
      { id: "workflow", href: "/dashboard/workflow", label: "Alur Kerja", icon: "grid" },
      { id: "review-queue", href: "/dashboard/review-queue", label: "Antrean Peninjauan", icon: "eye" },
      { id: "schedule", href: "/dashboard/schedule", label: "Jadwal Publikasi", icon: "calendar" },
      { id: "statistics", href: "/dashboard/statistics", label: "Statistik", icon: "arrow-up" },
      { id: "reports", href: "/dashboard/reports", label: "Pusat Pelaporan", icon: "file" },
    ],
  },
  {
    id: "learning",
    label: "Program & Pembelajaran",
    items: [
      { id: "training-programs", href: "/dashboard/training-programs", label: "Program Pelatihan", icon: "book" },
      { id: "learning-paths", href: "/dashboard/learning-paths", label: "Jalur Belajar", icon: "arrow" },
      { id: "microlearning", href: "/dashboard/microlearning", label: "Pembelajaran Singkat", icon: "clock" },
      { id: "webinars", href: "/dashboard/webinars", label: "Webinar & Live", icon: "video" },
      { id: "enrollments", href: "/dashboard/enrollments", label: "Konfirmasi Pendaftaran", icon: "check" },
      { id: "course-reviews", href: "/dashboard/course-reviews", label: "Ulasan Pelatihan", icon: "message" },
    ],
  },
  {
    id: "content",
    label: "Manajemen Konten (CMS)",
    items: [
      { id: "knowledge", href: "/dashboard/knowledge", label: "Pusat Pengetahuan", icon: "knowledge" },
      { id: "news", href: "/dashboard/news", label: "Berita", icon: "news" },
      { id: "announcements", href: "/dashboard/announcements", label: "Pengumuman", icon: "announcement" },
      { id: "faqs", href: "/dashboard/faqs", label: "FAQ", icon: "help" },
      { id: "banners", href: "/dashboard/banners", label: "Manajemen Banner", icon: "external" },
      { id: "recommendations", href: "/dashboard/recommendations", label: "Kurasi Rekomendasi", icon: "plus" },
    ],
  },
  {
    id: "assets",
    label: "Media & Taksonomi",
    items: [
      { id: "media", href: "/dashboard/media", label: "Pustaka Media", icon: "media" },
      { id: "media-gallery", href: "/dashboard/media-gallery", label: "Galeri Media", icon: "folder" },
      { id: "knowledge-hierarchy", href: "/dashboard/knowledge-hierarchy", label: "Struktur Pengetahuan", icon: "list" },
      { id: "taxonomy", href: "/dashboard/taxonomy", label: "Taksonomi & SEO", icon: "filter" },
    ],
  },
  {
    id: "platform",
    label: "Administrasi Platform",
    items: [
      { id: "users", href: "/dashboard/users", label: "Pengguna & Profil", icon: "users", requiredAnyRole: ["Portal Administrator","Super Administrator"] },
      {
        id: "roles",
        href: "/dashboard/roles",
        label: "Peran & Izin Akses",
        icon: "lock",
        requiredRole: "Portal Administrator",
        requiredAnyRole: ["Portal Administrator","Super Administrator"],
      },
      {
        id: "platform-configuration",
        href: "/dashboard/platform-configuration",
        label: "Konfigurasi Platform",
        icon: "settings",
        requiredRole: "Portal Administrator",
        requiredAnyRole: ["Portal Administrator"],
      },
    ],
  },
  {
    id: "security",
    label: "Keamanan & Pemantauan",
    items: [
      {
        id: "audit",
        href: "/dashboard/audit",
        label: "Audit Center",
        icon: "audit",
        requiredRole: "Portal Administrator",
        requiredAnyRole: ["Portal Administrator"],
      },
      {
        id: "integration-health",
        href: "/dashboard/integration-health",
        label: "Kesehatan Integrasi",
        icon: "health",
        requiredRole: "Portal Administrator",
        requiredAnyRole: ["Portal Administrator"],
      },
      {
        id: "moodle-events",
        href: "/dashboard/moodle-events",
        label: "Moodle Event Inbox",
        icon: "refresh",
        requiredRole: "Portal Administrator",
        requiredAnyRole: ["Portal Administrator"],
      },
    ],
  },
];

export const titleBySegment: Record<string, string> = {
  dashboard: "Dasbor",
  workflow: "Alur Kerja",
  "review-queue": "Antrean Peninjauan",
  "content-change-requests": "Permintaan Perubahan Data",
  schedule: "Jadwal Publikasi",
  statistics: "Statistik",
  reports: "Pusat Pelaporan",
  "integration-health": "Kesehatan Integrasi",
  "moodle-events": "Moodle Event Inbox",
  audit: "Audit Center",
  "platform-configuration": "Konfigurasi Platform",
  knowledge: "Pusat Pengetahuan",
  "knowledge-hierarchy": "Struktur Pengetahuan",
  news: "Berita",
  announcements: "Pengumuman",
  media: "Pustaka Media",
  "media-gallery": "Galeri Media & Video Hub",
  taxonomy: "Taksonomi & SEO",
  faqs: "FAQ",
  account: "Profil & Keamanan Akun",
  users: "Pengguna & Profil",
  roles: "Peran & Izin Akses",
  "training-programs": "Program Pelatihan",
  microlearning: "Pembelajaran Singkat",
  "learning-paths": "Jalur Belajar",
  webinars: "Webinar & Live",
  recommendations: "Kurasi Rekomendasi",
  notifications: "Pusat Notifikasi",
  create: "Buat baru",
  enrollments: "Konfirmasi Pendaftaran",
  banners: "Manajemen Banner",
  "course-reviews": "Ulasan Pelatihan",
};

export function isItemActive(href: string | undefined, pathname: string): boolean {
  if (!href) return false;
  if (href === "/dashboard") return pathname === "/dashboard";
  return pathname === href || pathname.startsWith(`${href}/`);
}

export function canAccessItem(item: NavigationItem, userRoles?: string[] | null, fallbackRole?: string): boolean {
  const roles = userRoles && userRoles.length > 0 ? userRoles : fallbackRole ? [fallbackRole] : [];
  if (item.requiredAnyRole && item.requiredAnyRole.length > 0) {
    return item.requiredAnyRole.some((role) => roles.includes(role));
  }
  if (item.requiredRole) {
    return roles.includes(item.requiredRole);
  }
  return true;
}

export function activeNavigationGroup(pathname: string, userRoles?: string[] | null, fallbackRole?: string): string | undefined {
  return navigationGroups.find(group => group.items.some(item =>
    !item.disabled && canAccessItem(item, userRoles, fallbackRole) && isItemActive(item.href, pathname),
  ))?.id;
}
