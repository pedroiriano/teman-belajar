import type { EnrolledCourse } from "./types";

export function courseProgress(course: EnrolledCourse): number | null {
  if (course.completed) return 100;
  return typeof course.progress === "number" && Number.isFinite(course.progress)
    ? Math.max(0, Math.min(100, course.progress)) : null;
}

export function courseState(course: EnrolledCourse) {
  if (course.completed) return "completed";
  const progress = courseProgress(course);
  if (progress === null) return "unknown";
  return progress > 0 ? "in_progress" : "not_started";
}

export function certificateJourney(course: EnrolledCourse) {
  if (course.completed) return {
    title: "Lulus di Moodle; sertifikat belum tercatat",
    detail: "Buka kursus dan aktivitas Sertifikat di Moodle. Penerbitan mengikuti aturan pelatihan; setelah terbit, perbarui progres di halaman ini.",
    action: "Buka sertifikat di Moodle",
  };
  if (course.completion_status === "unavailable") return {
    title: "Kriteria kelulusan belum tersedia",
    detail: "Moodle belum menyediakan kriteria kelulusan formal kursus ini. Hubungi pengelola pelatihan untuk mengatur kriteria dan aktivitas sertifikat. Progres aktivitas 100% belum berarti lulus.",
    action: "Buka kursus di Moodle",
  };
  return {
    title: "Persyaratan kelulusan belum selesai",
    detail: "Periksa aktivitas wajib, nilai lulus ujian, dan status penyelesaian di Moodle. Checklist aktivitas 100% tidak menggantikan nilai lulus atau kelulusan formal.",
    action: "Periksa persyaratan di Moodle",
  };
}

export function learningDate(seconds?: number | null) {
  if (!seconds || !Number.isFinite(seconds) || seconds <= 0) return "Belum tercatat";
  const date = new Date(seconds * 1000);
  return Number.isNaN(date.getTime()) ? "Belum tercatat" : date.toLocaleDateString("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: "Asia/Jakarta" });
}

export function moodleCollectionUrl(value: string | undefined, base: string) {
  if (!value || value.includes("\\")) return null;
  try {
    const url = new URL(value);
    const expected = new URL(base);
    return ["http:", "https:"].includes(url.protocol) && !url.username && !url.password && url.origin === expected.origin ? url.href : null;
  } catch { return null; }
}

export function collectionSummary(courses: EnrolledCourse[]) {
  const states = { completed: 0, in_progress: 0, not_started: 0, unknown: 0 };
  for (const course of courses) states[courseState(course)]++;
  const average = !courses.length || states.unknown > 0 ? null : Math.round(courses.reduce((sum, course) => sum + (courseProgress(course) ?? 0), 0) / courses.length);
  return { ...states, average };
}
