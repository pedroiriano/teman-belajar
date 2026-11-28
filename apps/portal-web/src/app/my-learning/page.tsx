import { getServerSession } from "next-auth/next";
import { authOptions } from "@/lib/auth";
import { redirect } from "next/navigation";
import Link from "next/link";
import { getBackendAccessToken } from "@/lib/server-auth";
import { CourseList } from "@/components/learning/course-list";
import { LearnerAnalyticsCard } from "@/components/learning/learner-analytics-card";
import { PortalIcon } from "@/components/portal-icon";
import type { EnrolledCourse, UserCertificate } from "@/lib/learning/types";
import { EngagementDiscovery } from "@/components/engagement/engagement-discovery";
import { LearningProgressRefresh } from "@/components/learning/learning-progress-refresh";
import { collectionSummary, moodleCollectionUrl, certificateJourney } from "@/lib/learning/collection";
import { PagedCards } from "@/components/techwind/paged-cards";

type LearningData = { error: "unmapped"; status: number } | { error: "unavailable"; status: number } | { error: "unauthorized"; status: number } | { error?: never; courses: EnrolledCourse[]; certificates: UserCertificate[]; certificatesAvailable: boolean };
async function getLearningData(token: string): Promise<LearningData> {
  const apiUrl = process.env.PORTAL_API_INTERNAL_URL;
  if (!apiUrl) return {error:"unavailable",status:503};
  const read = (path:string) => fetch(`${apiUrl}/api/v1/learning/${path}`, {headers:{Authorization:`Bearer ${token}`},cache:"no-store",signal:AbortSignal.timeout(10000)}).catch(()=>null);
  const [meRes,coursesRes,certsRes] = await Promise.all([read("me"),read("me/courses"),read("me/certificates")]);
  if ([meRes?.status,coursesRes?.status].some(status=>status===401||status===403)) return {error:"unauthorized",status:401};
  if (meRes?.status===404) return {error:"unmapped",status:404};
  if (!meRes?.ok||!coursesRes?.ok) return {error:"unavailable",status:503};
  try {
    const courses = await coursesRes.json();
    if(!Array.isArray(courses.data))return {error:"unavailable",status:503};
    const certs = certsRes?.ok ? await certsRes.json().catch(()=>null) : null;
    return {courses:courses.data,certificates:Array.isArray(certs?.data)?certs.data:[],certificatesAvailable:Array.isArray(certs?.data)};
  } catch {return {error:"unavailable",status:503};}
}

function LearningHero({
  firstName,
  total,
  inProgress,
  completed,
  certificateCount,
}: {
  firstName: string;
  total?: number;
  inProgress?: number;
  completed?: number;
  certificateCount?: number | null;
}) {
  const stats =
    total === undefined
      ? null
      : [
          [String(total), "Total Kursus"],
          [String(inProgress ?? 0), "Sedang Berjalan"],
          [String(completed ?? 0), "Selesai"],
          [certificateCount == null ? "—" : String(certificateCount), "Sertifikat Terbit"],
        ];
  return (
    <section className="portal-learning-hero rounded-2xl mb-8" data-techwind-pattern="course-dashboard-hero">
      <div className="relative z-10 max-w-2xl">
        <p className="portal-eyebrow !text-teal-200">Dasbor Pembelajar</p>
        <h1 className="mt-2 text-3xl font-extrabold sm:text-4xl text-white">
          Halo, {firstName}!
        </h1>
        <p className="mt-3 max-w-xl text-sm leading-relaxed text-slate-300">
          Lanjutkan kursus formal Anda dari Moodle, pantau pencapaian belajar, dan temukan wawasan mandiri yang relevan untuk mempercepat kompetensi Anda.
        </p>
        {stats && (
          <div className="mt-7 grid grid-cols-2 sm:grid-cols-4 gap-3 sm:gap-4">
            {stats.map(([value, label]) => (
              <div key={label} className="portal-learning-stat rounded-xl p-3 bg-white/10 backdrop-blur-sm border border-white/10 text-center">
                <strong className="block text-2xl sm:text-3xl font-extrabold text-white">{value}</strong>
                <span className="text-xs font-semibold text-teal-200">{label}</span>
              </div>
            ))}
          </div>
        )}
      </div>
      <div className="portal-learning-hero-art" aria-hidden="true">
        <PortalIcon name="graduation" className="h-16 w-16" />
        <span />
        <span />
      </div>
    </section>
  );
}

function CertificateCard({ cert, moodleBaseUrl }: { cert: UserCertificate; moodleBaseUrl:string }) {
  const downloadUrl=moodleCollectionUrl(cert.download_url,moodleBaseUrl);
  const verifyUrl=moodleCollectionUrl(cert.verify_url,moodleBaseUrl);
  const formattedDate =
    cert.timecreated > 0
      ? new Date(cert.timecreated * 1000).toLocaleDateString("id-ID", {
          day: "numeric",
          month: "long",
          year: "numeric",
        })
      : "Tanggal tidak tercatat";

  return (
    <div className="portal-card p-6 rounded-2xl border border-slate-100 dark:border-slate-800 shadow-sm hover:shadow-md transition-shadow flex flex-col justify-between gap-4 bg-white dark:bg-slate-900">
      <div className="flex items-start gap-4">
        <div className="h-12 w-12 rounded-xl bg-amber-50 dark:bg-amber-950/40 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
          <PortalIcon name="star" className="h-6 w-6" />
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-xs font-bold uppercase tracking-wider text-amber-600 dark:text-amber-400">
              {cert.certificate_name || "Sertifikat Kelulusan"}
            </span>
            <span className="text-[11px] font-bold text-emerald-600 bg-emerald-50 dark:bg-emerald-950/40 px-2.5 py-0.5 rounded-full border border-emerald-200 dark:border-emerald-800">
              Terverifikasi Moodle
            </span>
          </div>
          <h3 className="mt-1.5 font-bold text-base text-slate-900 dark:text-white leading-snug line-clamp-2">
            {cert.course_name || cert.course_shortname}
          </h3>
          <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
            <span>Diterbitkan: {formattedDate}</span>
            {cert.code && (
              <span className="font-mono bg-slate-100 dark:bg-slate-800 px-2 py-0.5 rounded text-[11px] text-slate-700 dark:text-slate-300">
                Kode: {cert.code}
              </span>
            )}
          </div>
        </div>
      </div>

      <div className="pt-3 border-t border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2">
        {cert.public_verification && cert.code ? (
          <Link
            href={`/certificates/verify?code=${encodeURIComponent(cert.code)}`}
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-400 hover:text-primary transition-colors"
          >
            <PortalIcon name="check" className="h-4 w-4 text-emerald-500" />
            <span>Verifikasi Keaslian</span>
          </Link>
        ) : cert.public_verification && verifyUrl ? (
          <a
            href={verifyUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-400 hover:text-primary transition-colors"
          >
            <PortalIcon name="check" className="h-4 w-4 text-emerald-500" />
            <span>Verifikasi Keaslian</span>
          </a>
        ) : <span className="text-xs text-slate-500 dark:text-slate-400">Sertifikat privat · verifikasi oleh pengelola</span>}
        {downloadUrl && (
          <a
            href={downloadUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-bold bg-primary hover:bg-primary-700 text-white shadow-sm transition-all"
          >
            <PortalIcon name="document" className="h-4 w-4" />
            <span>Unduh / Cetak PDF</span>
          </a>
        )}
      </div>
    </div>
  );
}

function CertificateJourneyCard({ course, moodleBaseUrl }: { course: EnrolledCourse; moodleBaseUrl: string }) {
  const journey = certificateJourney(course);
  return <article className="portal-card min-w-0 p-5">
    <p className="portal-eyebrow">{journey.title}</p>
    <h3 className="mt-2 break-words font-bold text-slate-900 dark:text-white">{course.full_name || course.short_name}</h3>
    <p className="portal-copy mt-2 text-sm">{journey.detail}</p>
    <a className="portal-button-secondary mt-4 inline-flex" href={`${moodleBaseUrl}/course/view.php?id=${course.id}`} target="_blank" rel="noopener noreferrer">{journey.action}<span className="sr-only"> (tab baru)</span></a>
  </article>;
}

export default async function MyLearningDashboard() {
  const session = await getServerSession(authOptions);
  if (!session) redirect("/api/auth/signin?callbackUrl=/my-learning");

  const accessToken = await getBackendAccessToken();
  if (!accessToken) {
    redirect("/api/auth/federated-logout");
  }

  const data = await getLearningData(accessToken);
  const firstName = session.user?.name?.split(" ")[0] || "Pembelajar";

  if (data.error === "unmapped") {
    return (
      <div className="portal-container py-10 sm:py-14">
        <LearningHero firstName={firstName} />
        <section className="portal-card my-10 p-7 text-center" aria-labelledby="learning-account-unmapped">
          <h2 id="learning-account-unmapped" className="text-2xl font-black text-slate-900 dark:text-white">Akun Belum Terhubung</h2>
          <p className="mx-auto mt-3 max-w-2xl text-slate-600 dark:text-slate-300">Akun pembelajaran formal Anda belum terhubung. Hubungi administrator untuk mengakses kursus Moodle; konten tersimpan dan rekomendasi Portal tetap tersedia di bawah ini.</p>
        </section>
        <EngagementDiscovery />
      </div>
    );
  }

  if (data.error === "unavailable" || data.error === "unauthorized") {
    return (
      <div className="portal-container py-10 sm:py-14">
        <LearningHero firstName={firstName} />
        <section className="portal-card my-10 p-7 text-center" aria-labelledby="learning-service-unavailable">
          <h2 id="learning-service-unavailable" className="text-2xl font-black text-slate-900 dark:text-white">{data.error === "unauthorized" ? "Sesi Kursus Perlu Diperbarui" : "Layanan Kursus Tidak Tersedia"}</h2>
          <p className="mx-auto mt-3 max-w-2xl text-slate-600 dark:text-slate-300">Data pembelajaran formal sementara tidak dapat dimuat. Konten tersimpan dan rekomendasi Portal tetap tersedia di bawah ini.</p>
          <LearningProgressRefresh />
          {data.error === "unauthorized" && <Link className="portal-button-primary mt-4" href="/api/auth/signin?callbackUrl=%2Fmy-learning">Masuk Ulang</Link>}
        </section>
        <EngagementDiscovery />
      </div>
    );
  }

  const courses: EnrolledCourse[] = data.courses;
  const certificates: UserCertificate[] = data.certificates || [];
  const inProgress = courses.filter((c) => !c.completed);
  const completed = courses.filter((c) => c.completed);

  const continueCourse = [...inProgress].sort((a, b) => {
    return (b.last_access || 0) - (a.last_access || 0);
  })[0];

  const summary = collectionSummary(courses);
  const certificatesAvailable = data.certificatesAvailable;
  const certifiedIds = new Set(certificates.map(cert=>cert.course_id));
  const withoutCertificate = certificatesAvailable ? courses.filter(course=>!certifiedIds.has(course.id)) : [];
  const moodleBaseUrl = process.env.MOODLE_PUBLIC_BASE_URL || process.env.TB_MOODLE_URL || "http://localhost:8182";

  return (
    <div className="portal-container py-10 sm:py-14">
      <div className="mb-5 flex justify-end"><LearningProgressRefresh /></div>
      <LearningHero
        firstName={firstName}
        total={courses.length}
        inProgress={summary.in_progress}
        completed={completed.length}
        certificateCount={certificatesAvailable ? certificates.length : null}
      />

      {/* Visual Learning Analytics Widget */}
      <LearnerAnalyticsCard courses={courses} certificates={certificates} certificatesAvailable={certificatesAvailable} />

      {/* Dual-Track Quick Navigation */}
      <div className="flex flex-wrap items-center justify-between gap-4 mb-4">
        <div className="flex flex-wrap items-center gap-2">
          <a
            href="#my-courses"
            className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-xl text-xs font-bold bg-teal-50 text-teal-700 dark:bg-teal-950/50 dark:text-teal-300 border border-teal-200 dark:border-teal-800 hover:bg-teal-100 transition-colors"
          >
            <PortalIcon name="graduation" className="h-3.5 w-3.5" />
            <span>Kursus Formal ({courses.length})</span>
          </a>
          <a
            href="#engagement-koleksi-anda"
            className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-xl text-xs font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-750 transition-colors"
          >
            <PortalIcon name="bookmark" className="h-3.5 w-3.5" />
            <span>Materi Mandiri & Bookmark</span>
          </a>
          {(
            <a
              href="#certificates"
              className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-xl text-xs font-bold bg-amber-50 dark:bg-amber-950/40 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-800 hover:bg-amber-100 transition-colors"
            >
              <PortalIcon name="star" className="h-3.5 w-3.5" />
              <span>Sertifikat ({certificatesAvailable ? certificates.length : "—"})</span>
            </a>
          )}
        </div>

        <Link
          href="/catalog"
          className="inline-flex items-center gap-1.5 text-xs font-bold text-teal-600 dark:text-teal-400 hover:underline"
        >
          <span>Jelajahi Katalog Baru</span>
          <PortalIcon name="chevron-right" className="h-3.5 w-3.5" />
        </Link>
      </div>

      <CourseList
        courses={courses}
        continueCourse={continueCourse}
        moodleBaseUrl={moodleBaseUrl}
      />

      {(
        <section id="certificates" className="mt-12 scroll-mt-28">
          <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
            <div>
              <h2 className="portal-section-title">Sertifikat Kelulusan Anda</h2>
              <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                Aktivitas wajib → nilai lulus → kelulusan resmi Moodle → sertifikat terbit → unduh dan cetak PDF.
              </p>
            </div>
            {certificates.length > 0 && (
              <span className="text-xs font-semibold px-3 py-1 rounded-full bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800">
                {certificates.length} Sertifikat Terbit
              </span>
            )}
          </div>
          <p className="portal-copy mb-5 text-sm">Sertifikat diterbitkan oleh Moodle sesuai ketentuan pelatihan. Setelah PDF terbuka, gunakan ikon cetak pada penampil PDF atau Ctrl+P (Mac: Cmd+P). Persentase aktivitas dan kelulusan formal adalah dua hal berbeda.</p>
          {certificates.length > 0 ? (
            <PagedCards label="Sertifikat Saya" className="grid gap-4 lg:grid-cols-2">
              {certificates.map((cert) => (
                <CertificateCard key={cert.id} cert={cert} moodleBaseUrl={moodleBaseUrl} />
              ))}
            </PagedCards>
          ) : null}
          {!certificatesAvailable && <p role="status" className="portal-copy">Data sertifikat belum dapat dimuat. Pilih Perbarui progres Moodle untuk mencoba lagi.</p>}
          {certificatesAvailable && certificates.length === 0 && <p className="portal-copy">Belum ada sertifikat yang diterbitkan untuk akun Anda.</p>}
          {withoutCertificate.length > 0 && (
            <PagedCards label="Status penerbitan sertifikat" className="mt-5 grid gap-4 lg:grid-cols-2">
              {withoutCertificate.map((course) => (
                <CertificateJourneyCard
                  key={course.id}
                  course={course}
                  moodleBaseUrl={moodleBaseUrl}
                />
              ))}
            </PagedCards>
          )}
        </section>
      )}

      <EngagementDiscovery />
    </div>
  );
}
