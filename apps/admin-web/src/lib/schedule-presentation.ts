import type { ScheduleEvent } from "@/types/schedule";

export function jakartaDate(now = new Date()): string {
  const parts = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta", year: "numeric", month: "2-digit", day: "2-digit" }).formatToParts(now);
  const value = (type: string) => parts.find(part => part.type === type)?.value;
  return `${value("year")}-${value("month")}-${value("day")}`;
}

export function calendarDates(month: string): string[] {
  const [year, number] = month.split("-").map(Number);
  const first = new Date(Date.UTC(year, number - 1, 1));
  const offset = (first.getUTCDay() + 6) % 7;
  const days = new Date(Date.UTC(year, number, 0)).getUTCDate();
  const length = Math.ceil((offset + days) / 7) * 7;
  return Array.from({ length }, (_, index) => new Date(Date.UTC(year, number - 1, 1 - offset + index)).toISOString().slice(0, 10));
}

export function isPublication(event: ScheduleEvent): boolean {
  return /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i.test(event.id) && !!event.entityId && !event.entityId.startsWith("auto-");
}

export function scheduleSource(event: ScheduleEvent): string {
  if (event.id.startsWith("cohort-")) return "Mulai cohort; bukan status kelulusan atau publikasi program";
  if (event.id.startsWith("webinar-")) return "Mulai webinar; kelola sesi di modul Webinar";
  if (event.id.startsWith("announcement-")) return "Awal periode pengumuman; visibilitas mengikuti status dan periode";
  if (event.entityId?.startsWith("auto-")) return "Agenda internal; tidak menerbitkan konten ke Publik";
  return "Publikasi konten; tampil setelah proses berhasil dan syarat modul terpenuhi";
}

export const publicScheduleLists: Record<string, string> = {
  news: "/news", knowledge: "/knowledge", announcements: "/announcements", microlearning: "/microlearning",
  training_programs: "/training-programs", learning_paths: "/learning-paths", faqs: "/help", webinars: "/webinars",
};
