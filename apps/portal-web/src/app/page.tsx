import Link from "next/link";
import { PortalIcon } from "@/components/portal-icon";

/* eslint-disable @next/next/no-img-element -- licensed Techwind assets and validated Media endpoints */

import {
  formatDate,
  BrowseCategoriesSection,
  HomepageCtaSection,
  HomepageMediaSection,
  HomepageSearchSection,
  ImpactCounterSection,
  TechwindCourseCard,
  TechwindFaqSection,
  TechwindHorizontalNewsCard,
  TechwindPortfolioCard,
  type CategoryItem,
  type HomepageSearchItem,
  type ImpactStatItem,
} from "@/components/techwind";
import { HomepageBanners } from "@/components/techwind/homepage-banners";
import { getActiveBanners } from "@/lib/banners";
import { getPublicFAQs } from "@/lib/faqs";
import { listLearningPaths } from "@/lib/learning-paths";
import { listMediaCollections } from "@/lib/media-gallery";
import { listMicrolearning } from "@/lib/microlearning";
import { getPublicPlatformConfiguration, publicMediaPath } from "@/lib/platform-configuration";
import { getCuratedRecommendations } from "@/lib/recommendations";
import { listTrainingPrograms } from "@/lib/training-programs";

type News = { id: string; slug: string; title: string; excerpt?: string; published_at?: string };
type Announcement = { id: string; slug: string; title: string; body: string; start_at?: string; end_at?: string };

async function getNews(page: number = 1, limit: number = 4): Promise<{ data: News[]; error?: true }> {
  const apiBase = process.env.PORTAL_API_INTERNAL_URL;
  if (!apiBase) return { data: [], error: true };
  try {
    const res = await fetch(`${apiBase}/api/v1/news?page=${page}&page_size=${limit}`, { cache: "no-store", signal: AbortSignal.timeout(8_000) });
    if (!res.ok) return { data: [], error: true };
    const payload = await res.json();
    return { ...payload, data: Array.isArray(payload.data) ? payload.data : [] };
  } catch { return { data: [], error: true }; }
}

async function getAnnouncements(limit: number = 8): Promise<{ data: Announcement[]; error?: true }> {
  const apiBase = process.env.PORTAL_API_INTERNAL_URL;
  if (!apiBase) return { data: [], error: true };
  try {
    const res = await fetch(`${apiBase}/api/v1/announcements?page_size=${limit}`, { cache: "no-store", signal: AbortSignal.timeout(8_000) });
    if (!res.ok) return { data: [], error: true };
    const payload = await res.json();
    return { ...payload, data: Array.isArray(payload.data) ? payload.data : [] };
  } catch { return { data: [], error: true }; }
}

function ContentState({error,empty,label}:{error?:boolean;empty:boolean;label:string}) {
  if (!error && !empty) return null;
  return <p role={error ? "status" : undefined} className="portal-card my-4 p-5 text-sm text-slate-700 dark:text-slate-200">{error ? `${label} belum dapat dimuat. Bagian lain tetap tersedia. Muat ulang halaman untuk mencoba kembali.` : `Belum ada ${label.toLowerCase()} yang diterbitkan.`}</p>;
}

export default async function Home() {
  const [
    faqResult,
    configuration,
    trainingResult,
    microlearningResult,
    learningPathResult,
    newsResult,
    announcementsResult,
    mediaResult,
    recommendationsResult,
    activeBanners,
  ] = await Promise.all([
    getPublicFAQs(),
    getPublicPlatformConfiguration(),
    listTrainingPrograms("", 1),
    listMicrolearning("", "", 1),
    listLearningPaths("", 1),
    getNews(1, 4),
    getAnnouncements(8),
    listMediaCollections("", "", 1),
    getCuratedRecommendations(6),
    getActiveBanners().catch(() => []),
  ]);

  const curatedRecommendations = recommendationsResult.data;

  const rawFaqs = faqResult.data.flatMap((group) => group.items);
  const faqs = rawFaqs.slice(0, 6);

  const sectionProps = (key: string, defaultOrder = 99) => {
    const section = configuration.homepage.sections.find((item) => item.key === key);
    return { hidden: section ? !section.visible : false, style: { order: section?.order ?? defaultOrder } };
  };

  const bannerMedia = publicMediaPath(configuration.banner.media_id);

  // Map real catalog courses
  const realCourses = [
    ...trainingResult.data.map((item, idx) => ({
      id: `tp-${item.id}`,
      href: `/training-programs/${item.slug}`,
      image: `/techwind-hero/course/c${(idx % 10) + 1}.jpg`,
      category: "Pelatihan Penuh",
      title: item.title,
      summary: item.summary || "Bangun keterampilan melalui materi terstruktur, praktik, dan proyek yang relevan.",
      materialCount: item.courses?.length,
      duration: "Sesuai Jadwal",
      badge: "Moodle",
    })),
    ...microlearningResult.data.map((item, idx) => ({
      id: `ml-${item.id}`,
      href: `/microlearning/${item.slug}`,
      image: item.featured_media_id ? `/media/${encodeURIComponent(item.featured_media_id)}` : `/techwind-hero/course/c${((idx + 3) % 10) + 1}.jpg`,
      category: "Pembelajaran Singkat",
      title: item.title,
      summary: item.summary || "Akses materi ringkas dan terkurasi untuk meningkatkan pemahaman kompetensi harian.",
      materialCount: 1,
      duration: `${item.duration_minutes} menit`,
      badge: "Singkat",
    })),
    ...learningPathResult.data.map((item, idx) => ({
      id: `lp-${item.id}`,
      href: `/learning-paths/${item.slug}`,
      image: `/techwind-hero/course/c${((idx + 6) % 10) + 1}.jpg`,
      category: "Jalur Belajar",
      title: item.version.title,
      summary: item.version.summary || "Ikuti rangkaian pembelajaran bertahap untuk membangun kompetensi terarah.",
      materialCount: item.version.items.length,
      duration: `Versi ${item.version.number}`,
      badge: "Jalur",
    })),
  ];

  // Only published catalog data; never fill vacant slots with demo records.
  const courseItems = realCourses.slice(0, 6);

  const count = (result:{error?:boolean;pagination?:{total:number};total?:number}) => result.error ? "Belum tersedia" : String(result.pagination?.total ?? result.total ?? 0);
  const dynamicCategories: CategoryItem[] = [
    {id:"training",title:"Pelatihan Penuh",lessonCount:count(trainingResult)+" program terbit",href:"/training-programs",iconName:"ri-book-open-line"},
    {id:"microlearning",title:"Pembelajaran Singkat",lessonCount:count(microlearningResult)+" materi terbit",href:"/microlearning",iconName:"ri-time-line"},
    {id:"paths",title:"Jalur Belajar",lessonCount:count(learningPathResult)+" jalur terbit",href:"/learning-paths",iconName:"ri-route-line"},
  ];
  const impactStats: ImpactStatItem[] = [
    {id:"training",value:count(trainingResult),label:"Program Terbit",description:"Jumlah program pelatihan yang tersedia di katalog publik.",iconName:"ri-book-open-line"},
    {id:"microlearning",value:count(microlearningResult),label:"Materi Singkat Terbit",description:"Jumlah materi singkat yang tersedia di katalog publik.",iconName:"ri-time-line"},
    {id:"paths",value:count(learningPathResult),label:"Jalur Belajar Terbit",description:"Jumlah jalur belajar yang tersedia di katalog publik.",iconName:"ri-route-line"},
    {id:"media",value:count(mediaResult),label:"Koleksi Media Terbit",description:"Jumlah koleksi galeri yang tersedia untuk publik.",iconName:"ri-image-line"},
  ];
  const newsList = newsResult.data;
  const announcementItems = announcementsResult.data.slice(0,4);
  const mediaItems = mediaResult.data.map(col => {
    const cover = col.items.find(item => item.featured) || col.items[0];
    return {id:col.id,slug:col.slug,title:col.title,kind:col.kind,image:cover ? `/media/${encodeURIComponent(cover.media_id)}` : "/teman-belajar-social.svg"};
  });

  // Search preview items across all content domains for Section 3
  const searchableItems: HomepageSearchItem[] = [
    // 2. Training Programs
    ...trainingResult.data.map((prog, idx) => ({
      id: `srch-tp-${prog.id}`,
      slug: prog.slug,
      title: prog.title,
      summary: prog.summary || "Program pelatihan penuh terstruktur dengan kurikulum bertahap.",
      image: `/techwind-hero/course/c${((idx + 2) % 10) + 1}.jpg`,
      domain: "training" as const,
      domainLabel: "Pelatihan Penuh",
      detailUrl: `/training-programs/${prog.slug}`,
      actionLabel: "Lihat pelatihan",
      badge: "Program Penuh",
      metaValue: `${prog.courses?.length || 0} Course`,
    })),
    // 3. Microlearning
    ...microlearningResult.data.map((ml, idx) => ({
      id: `srch-ml-${ml.id}`,
      slug: ml.slug,
      title: ml.title,
      summary: ml.summary || "Akses materi ringkas dan terkurasi untuk pemahaman kompetensi harian.",
      image: ml.featured_media_id ? `/media/${encodeURIComponent(ml.featured_media_id)}` : `/techwind-hero/course/c${((idx + 4) % 10) + 1}.jpg`,
      domain: "microlearning" as const,
      domainLabel: "Pembelajaran Singkat",
      detailUrl: `/microlearning/${ml.slug}`,
      actionLabel: "Pelajari materi",
      badge: "Materi singkat",
      metaValue: `${ml.duration_minutes} menit`,
    })),
    // 4. Learning Paths
    ...learningPathResult.data.map((lp, idx) => ({
      id: `srch-lp-${lp.id}`,
      slug: lp.slug,
      title: lp.version.title,
      summary: lp.version.summary || "Ikuti rangkaian pembelajaran bertahap untuk membangun kompetensi terarah.",
      image: `/techwind-hero/course/c${((idx + 6) % 10) + 1}.jpg`,
      domain: "learningPath" as const,
      domainLabel: "Jalur Belajar",
      detailUrl: `/learning-paths/${lp.slug}`,
      actionLabel: "Lihat jalur",
      badge: "Roadmap",
      metaValue: `${lp.version.items?.length || 0} Langkah`,
    })),
    // 5. News
    ...newsList.map((news, idx) => ({
      id: `srch-news-${news.id}`,
      slug: news.slug,
      title: news.title,
      summary: news.excerpt || "Dapatkan informasi terbaru tentang program, layanan, dan peluang pembelajaran.",
      image: `/techwind-hero/blog/0${(idx % 6) + 2}.jpg`,
      domain: "news" as const,
      domainLabel: "Berita",
      detailUrl: `/news/${news.slug}`,
      actionLabel: "Baca berita",
      badge: "Berita Terkini",
      metaValue: news.published_at ? formatDate(news.published_at) : "Editorial",
    })),
    // 6. Announcements
    ...announcementItems.map((ann, idx) => ({
      id: `srch-ann-${ann.id}`,
      slug: ann.slug,
      title: ann.title,
      summary: "Pemberitahuan resmi dan informasi operasional platform pembelajaran.",
      image: `/techwind-hero/portfolio/${(idx % 6) + 1}.jpg`,
      domain: "announcement" as const,
      domainLabel: "Pengumuman",
      detailUrl: `/announcements/${ann.slug}`,
      actionLabel: "Lihat pengumuman",
      badge: "Pengumuman",
      metaValue: "Resmi",
    })),
  ];

  return (
    <div className="flex flex-col">
      {configuration.banner.enabled ? (
        <aside className="border-b border-sky-200 bg-sky-50" aria-label="Informasi utama" style={{ order: 0 }}>
          <div className="portal-container flex flex-col gap-4 py-4 sm:flex-row sm:items-center">
            {bannerMedia ? <img src={bannerMedia} alt="" className="h-14 w-20 rounded-lg object-cover" /> : null}
            <div className="min-w-0 flex-1">
              <p className="font-bold text-slate-900">{configuration.banner.title}</p>
              <p className="mt-1 text-sm text-slate-600">{configuration.banner.body}</p>
            </div>
            {configuration.banner.href ? (
              <Link href={configuration.banner.href} className="portal-button-secondary shrink-0">
                Selengkapnya
              </Link>
            ) : null}
          </div>
        </aside>
      ) : null}

      {/* 1. HERO SLIDER (#beranda) */}
      <div {...sectionProps("hero", 1)} data-techwind-pattern="index-course-hero" id="beranda">
        <HomepageBanners initialSlides={activeBanners} />
      </div>

      {/* 2. KATEGORI PILIHAN (#kategori-pilihan) */}
      <BrowseCategoriesSection
        {...sectionProps("topics", 2)}
        categories={dynamicCategories}
      />

      {/* 3. PELATIHAN UNGGULAN & TERPOPULER (#pelatihan-unggulan) */}
      <section
        {...sectionProps("learning", 3)}
        className="relative md:py-24 py-16 overflow-hidden bg-white dark:bg-slate-900"
        id="pelatihan-unggulan"
      >
        <div className="container relative">
          <div className="grid grid-cols-1 pb-8 text-center">
            <span className="text-primary text-sm font-bold uppercase tracking-wider block mb-2">
              Katalog Pembelajaran
            </span>
            <h2 className="mb-4 md:text-3xl md:leading-normal text-2xl leading-normal font-bold text-slate-900 dark:text-white">
              Jelajahi Pembelajaran
            </h2>
            <p className="text-slate-400 max-w-xl mx-auto text-base">
              Program, materi singkat, dan jalur belajar yang telah diterbitkan pengelola.
            </p>
          </div>

          <ContentState error={trainingResult.error} empty={trainingResult.data.length===0} label="Program pelatihan" />
          <ContentState error={microlearningResult.error} empty={microlearningResult.data.length===0} label="Pembelajaran singkat" />
          <ContentState error={learningPathResult.error} empty={learningPathResult.data.length===0} label="Jalur belajar" />
          <div className="grid grid-cols-1 lg:grid-cols-3 md:grid-cols-2 gap-[30px]">
            {courseItems.map((course) => (
              <TechwindCourseCard
                key={course.id}
                href={course.href}
                image={course.image}
                category={course.category}
                title={course.title}
                summary={course.summary}
                materialCount={course.materialCount}
                duration={course.duration}
                badge={course.badge}
              />
            ))}
          </div>

          <div className="grid md:grid-cols-12 grid-cols-1 mt-8">
            <div className="md:col-span-12 flex flex-wrap items-center justify-center gap-3 text-center">
              <Link
                className="py-2.5 px-6 inline-flex items-center justify-center gap-2 font-semibold tracking-wide border align-middle duration-500 text-base text-center bg-primary hover:bg-primary/90 border-primary text-white rounded-md transition-all shadow-sm group"
                href="/catalog"
              >
                <span>Buka Katalog Terpadu</span>
                <svg className="size-4 inline-block transition-transform duration-300 group-hover:translate-x-1" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2.5" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" d="M14 5l7 7m0 0l-7 7m7-7H3" />
                </svg>
              </Link>
              <Link
                className="py-2.5 px-6 inline-flex items-center justify-center gap-1.5 font-semibold tracking-wide border align-middle duration-500 text-base text-center bg-transparent hover:bg-primary border-primary text-primary hover:text-white rounded-md transition-all shadow-sm"
                href="/training-programs"
              >
                <span>Lihat Pelatihan Formal</span>
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* 4. STATISTIK DAMPAK PEMBELAJARAN (#statistik-dampak) */}
      <ImpactCounterSection
        {...sectionProps("stats", 4)}
        stats={impactStats}
      />

      {/* 5. REKOMENDASI PILIHAN EDITOR (#rekomendasi) */}
      {curatedRecommendations.length > 0 ? (
        <section
          {...sectionProps("recommendations", 5)}
          className="relative md:py-24 py-16 bg-gray-50 dark:bg-slate-800"
          id="rekomendasi"
        >
          <div className="container relative">
            <div className="grid md:grid-cols-12 grid-cols-1 pb-8 items-end">
              <div className="lg:col-span-8 md:col-span-6 md:text-start text-center">
                <span className="text-primary text-sm font-bold uppercase tracking-wider block mb-2">
                  Kurasi Spesial
                </span>
                <h2 className="mb-4 md:text-3xl md:leading-normal text-2xl leading-normal font-bold text-slate-900 dark:text-white">
                  Rekomendasi Pilihan Editor
                </h2>
                <p className="text-slate-400 max-w-xl text-base">
                  Materi terpilih yang dikurasi khusus oleh tim editorial untuk mendukung akselerasi kompetensi Anda.
                </p>
              </div>
              <div className="lg:col-span-4 md:col-span-6 md:text-end hidden md:block">
                <Link
                  className="relative inline-flex items-center gap-1.5 font-semibold tracking-wide text-base text-slate-400 hover:text-primary duration-500 ease-in-out group"
                  href="/catalog"
                >
                  <span>Lihat Semua Katalog</span>
                  <svg className="size-4 inline-block transition-transform duration-300 group-hover:translate-x-1" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2.5" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" d="M14 5l7 7m0 0l-7 7m7-7H3" />
                  </svg>
                </Link>
              </div>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 md:grid-cols-2 gap-[30px] mt-8">
              {curatedRecommendations.map((item, idx) => (
                <div
                  key={`rec-${item.target_type}-${item.target_id}`}
                  className="group rounded-md shadow-sm dark:shadow-gray-800 bg-white dark:bg-slate-900 transition-all duration-500 hover:scale-[1.02] hover:shadow-md flex flex-col overflow-hidden"
                >
                  <div className="relative overflow-hidden">
                    <img
                      src={`/techwind-hero/course/c${((idx + 1) % 10) + 1}.jpg`}
                      alt=""
                      className="w-full h-48 object-cover group-hover:scale-105 duration-500"
                    />
                    <div className="absolute top-4 start-4">
                      <span className="bg-primary/90 text-white text-[12px] px-2.5 py-1 font-semibold rounded-full flex items-center gap-1 shadow-sm">
                        <svg className="size-3.5 fill-current" viewBox="0 0 24 24">
                          <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z" />
                        </svg>
                        Pilihan Editor
                      </span>
                    </div>
                  </div>

                  <div className="p-6 flex flex-col flex-1">
                    <div className="flex items-center justify-between mb-2">
                      <span className="text-xs font-semibold text-primary uppercase tracking-wider">
                        {item.target_type === "microlearning" ? "Pembelajaran Singkat" : "Pusat Pengetahuan"}
                      </span>
                      <span className="text-xs text-slate-400">
                        {item.published_at ? formatDate(item.published_at) : "Unggulan"}
                      </span>
                    </div>

                    <h3 className="text-lg font-bold text-slate-900 dark:text-white group-hover:text-primary duration-300 line-clamp-2">
                      <Link href={item.url}>
                        {item.title}
                      </Link>
                    </h3>

                    {item.summary && (
                      <p className="text-slate-400 text-sm mt-3 line-clamp-3 leading-relaxed">
                        {item.summary}
                      </p>
                    )}

                    <div className="mt-auto pt-5 border-t border-gray-100 dark:border-gray-800 flex items-center justify-between">
                      <span className="text-xs font-medium text-slate-400 flex items-center gap-1">
                        <svg className="size-3.5 text-primary inline" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2">
                          <path strokeLinecap="round" strokeLinejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
                        </svg>
                        Terkurasi
                      </span>
                      <Link
                        href={item.url}
                        className="inline-flex items-center gap-1 text-sm font-semibold text-primary hover:text-primary/80 duration-300"
                      >
                        <span>Pelajari</span>
                        <svg className="size-3.5 inline-block transition-transform duration-300 group-hover:translate-x-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2.5">
                          <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
                        </svg>
                      </Link>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>
      ) : null}

      {recommendationsResult.error ? <div {...sectionProps("recommendations",5)} className="portal-container"><ContentState error empty label="Rekomendasi" /></div> : null}
      {/* 6. PUSAT PEMBELAJARAN DAN PENGETAHUAN (#pusat-pengetahuan & #cari) */}
      <section
        {...sectionProps("search", 6)}
        className="relative md:py-24 py-16 bg-gray-50 dark:bg-slate-800"
        id="pusat-pengetahuan"
        aria-labelledby="search-heading"
      >
        <div className="container relative">
          <div className="grid grid-cols-1 pb-8 text-center">
            <span className="text-primary font-semibold uppercase tracking-wider text-sm">
              Pusat pembelajaran dan pengetahuan
            </span>
            <h2
              className="mt-2 mb-4 md:text-3xl md:leading-normal text-2xl leading-normal font-bold text-slate-900 dark:text-white"
              id="search-heading"
            >
              Temukan Materi untuk Tujuan Anda
            </h2>
            <p className="text-slate-400 max-w-2xl mx-auto text-base">
              Cari kelas, pelatihan penuh, pembelajaran singkat, webinar, jalur belajar, berita, dan pengumuman berdasarkan kebutuhan Anda.
            </p>
          </div>

          <HomepageSearchSection
            initialItems={searchableItems}
            totalAvailableCount={searchableItems.length}
          />
        </div>
      </section>

      {/* 7. BERITA UNGGULAN KAMI (#berita) */}
      <section
        {...sectionProps("news", 7)}
        className="relative md:py-24 py-16 bg-white dark:bg-slate-900"
        id="berita"
      >
        <div className="container relative">
          <div className="grid md:grid-cols-12 grid-cols-1 pb-8 items-end">
            <div className="lg:col-span-8 md:col-span-6 md:text-start text-center">
              <h2 className="mb-4 md:text-3xl md:leading-normal text-2xl leading-normal font-bold text-slate-900 dark:text-white">
                Berita Terbaru
              </h2>
              <p className="text-slate-400 max-w-xl text-base">
                Ikuti kabar terbaru tentang program dan layanan pembelajaran.
              </p>
            </div>
            <div className="lg:col-span-4 md:col-span-6 md:text-end hidden md:block">
              <Link
                className="relative inline-flex items-center gap-1.5 font-semibold tracking-wide text-base text-slate-400 hover:text-primary duration-500 ease-in-out group"
                href="/news"
              >
                <span>Semua Berita</span>
                <svg className="size-4 inline-block transition-transform duration-300 group-hover:translate-x-1" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2.5" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" d="M14 5l7 7m0 0l-7 7m7-7H3" />
                </svg>
              </Link>
            </div>
          </div>

          <ContentState error={newsResult.error} empty={newsList.length===0} label="Berita" />
          <div className="grid md:grid-cols-12 grid-cols-1 mt-8 gap-[30px]">
            {/* Left Column: Horizontal News Cards */}
            <div className="lg:col-span-8 md:col-span-6">
              <div className="grid grid-cols-1 gap-[30px]">
                {newsList.map((news, idx) => (
                  <TechwindHorizontalNewsCard
                    key={news.id}
                    href={`/news/${news.slug}`}
                    image={`/techwind-hero/blog/0${(idx % 6) + 2}.jpg`}
                    title={news.title}
                    summary={news.excerpt || "Dapatkan informasi terbaru tentang program, layanan, dan peluang pembelajaran untuk pengembangan kompetensi."}
                  />
                ))}
              </div>
            </div>

            {/* Right Column: Sticky Sidebar */}
            <div className="lg:col-span-4 md:col-span-6">
              <div className="sticky top-24">
                {/* Box 1: Postingan Terbaru */}
                <h5 className="text-base font-bold bg-gray-50 dark:bg-slate-800 shadow-sm dark:shadow-gray-800 rounded-md p-3 text-center text-slate-900 dark:text-white">
                  Postingan Terbaru
                </h5>
                <div className="mt-5 space-y-4">
                  {newsList.slice(0, 3).map((news, idx) => (
                    <div key={`recent-${news.id}`} className="flex items-center gap-3">
                      <img
                        src={`/techwind-hero/blog/0${(idx % 6) + 2}.jpg`}
                        alt=""
                        className="size-16 rounded-md object-cover shadow-sm shrink-0"
                      />
                      <div className="min-w-0 flex-1">
                        <Link
                          href={`/news/${news.slug}`}
                          className="font-semibold text-sm hover:text-primary duration-300 block line-clamp-2 text-slate-900 dark:text-white"
                        >
                          {news.title}
                        </Link>
                        <span className="text-xs text-slate-400 mt-1 block">
                          {news.published_at ? formatDate(news.published_at) : "Tanggal belum tersedia"}
                        </span>
                      </div>
                    </div>
                  ))}
                </div>

                {/* Box 2: Jelajahi */}
                <h5 className="text-base font-bold bg-gray-50 dark:bg-slate-800 shadow-sm dark:shadow-gray-800 rounded-md p-3 text-center mt-8 text-slate-900 dark:text-white">
                  Jelajahi
                </h5>
                <ul className="list-none text-center mt-5 flex flex-wrap justify-center gap-2">
                  <li>
                    <Link
                      className="size-9 inline-flex items-center justify-center text-base text-gray-400 hover:text-white border border-gray-100 dark:border-gray-800 rounded-md hover:border-primary dark:hover:border-primary hover:bg-primary dark:hover:bg-primary duration-500 transition-colors"
                      href="/learning-paths"
                      aria-label="Jalur belajar"
                    >
                      <svg className="size-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7" />
                      </svg>
                    </Link>
                  </li>
                  <li>
                    <Link
                      className="size-9 inline-flex items-center justify-center text-base text-gray-400 hover:text-white border border-gray-100 dark:border-gray-800 rounded-md hover:border-primary dark:hover:border-primary hover:bg-primary dark:hover:bg-primary duration-500 transition-colors"
                      href="/news"
                      aria-label="Berita"
                    >
                      <svg className="size-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M19 20H5a2 2 0 01-2-2V6a2 2 0 012-2h10a2 2 0 012 2v1m2 13a2 2 0 01-2-2V7m2 13a2 2 0 002-2V9a2 2 0 00-2-2h-2m-4-3H9M7 16h6M7 8h6v4H7V8z" />
                      </svg>
                    </Link>
                  </li>
                  <li>
                    <Link
                      className="size-9 inline-flex items-center justify-center text-base text-gray-400 hover:text-white border border-gray-100 dark:border-gray-800 rounded-md hover:border-primary dark:hover:border-primary hover:bg-primary dark:hover:bg-primary duration-500 transition-colors"
                      href="/announcements"
                      aria-label="Pengumuman"
                    >
                      <svg className="size-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" />
                      </svg>
                    </Link>
                  </li>
                  <li>
                    <Link
                      className="size-9 inline-flex items-center justify-center text-base text-gray-400 hover:text-white border border-gray-100 dark:border-gray-800 rounded-md hover:border-primary dark:hover:border-primary hover:bg-primary dark:hover:bg-primary duration-500 transition-colors"
                      href="/help"
                      aria-label="Pertanyaan yang sering diajukan"
                    >
                      <svg className="size-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                      </svg>
                    </Link>
                  </li>
                  <li>
                    <Link
                      className="size-9 inline-flex items-center justify-center text-base text-gray-400 hover:text-white border border-gray-100 dark:border-gray-800 rounded-md hover:border-primary dark:hover:border-primary hover:bg-primary dark:hover:bg-primary duration-500 transition-colors"
                      href="/media-gallery"
                      aria-label="Media dan galeri"
                    >
                      <svg className="size-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
                      </svg>
                    </Link>
                  </li>
                </ul>

                {/* Box 3: Jelajahi Topik */}
                <h5 className="text-base font-bold bg-gray-50 dark:bg-slate-800 shadow-sm dark:shadow-gray-800 rounded-md p-3 text-center mt-8 text-slate-900 dark:text-white">
                  Jelajahi Topik
                </h5>
                <ul className="list-none text-center mt-5 flex flex-wrap justify-center gap-2">
                  {["Pembelajaran", "Kompetensi", "Digital", "Kepemimpinan", "Kolaborasi", "Produktivitas", "Data", "Keamanan"].map((tag) => (
                    <li key={tag} className="inline-block">
                      <Link
                        className="px-3 py-1 text-slate-400 hover:text-white dark:hover:text-white bg-gray-50 dark:bg-slate-800 text-xs hover:bg-primary dark:hover:bg-primary rounded-md shadow-sm dark:shadow-gray-800 duration-500 inline-block font-medium transition-colors"
                        href={`/search?q=${encodeURIComponent(tag.toLowerCase())}`}
                      >
                        {tag}
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* 8. PENGUMUMAN (#pengumuman) */}
      <section
        {...sectionProps("announcements", 8)}
        className="relative md:py-24 py-16 bg-gray-50 dark:bg-slate-800"
        id="pengumuman"
      >
        <div className="container relative">
          <div className="grid grid-cols-1 pb-8 text-center">
            <h2 className="mb-4 md:text-3xl md:leading-normal text-2xl leading-normal font-bold text-slate-900 dark:text-white">
              Pengumuman
            </h2>
            <p className="text-slate-400 max-w-xl mx-auto text-base">
              Informasi dan pemberitahuan resmi terbaru untuk Anda.
            </p>
          </div>

          <ContentState error={announcementsResult.error} empty={announcementItems.length===0} label="Pengumuman" />
          <div className="grid lg:grid-cols-4 md:grid-cols-2 grid-cols-1 gap-6 mt-8">
            {announcementItems.map((ann, idx) => (
              <TechwindPortfolioCard
                key={ann.id}
                href={`/announcements/${ann.slug}`}
                image={`/techwind-hero/portfolio/${(idx % 6) + 1}.jpg`}
                title={ann.title}
                subtitle="Pengumuman"
                aspect="aspect-[4/3]"
              />
            ))}
          </div>

          <div className="mt-8 text-center">
            <Link
              className="py-2 px-5 inline-flex items-center justify-center gap-1.5 font-semibold tracking-wide border align-middle duration-500 text-base text-center bg-transparent hover:bg-primary border-primary text-primary hover:text-white rounded-md transition-all shadow-sm"
              href="/announcements"
            >
              <span>Selengkapnya</span>
              <PortalIcon name="chevron-right" className="h-4 w-4" />
            </Link>
          </div>
        </div>
      </section>

      <div {...sectionProps("media",10)}>
        <div className="portal-container"><ContentState error={mediaResult.error} empty={mediaItems.length===0} label="Koleksi media" /></div>
        {mediaItems.length > 0 ? <HomepageMediaSection mediaItems={mediaItems} /> : null}
      </div>

      {/* 11. AJAKAN BELAJAR (CTA BANNER) (#ajakan-belajar) */}
      <HomepageCtaSection
        {...sectionProps("cta", 11)}
      />

      {/* 12. PERTANYAAN YANG SERING DIAJUKAN (#faq) */}
      <section
        {...sectionProps("faq", 12)}
        className="relative md:py-24 py-16 bg-gray-50 dark:bg-slate-800"
        id="faq"
      >
        <div className="container relative">
          <div className="grid grid-cols-1 pb-8 text-center">
            <h2 className="mb-4 md:text-3xl md:leading-normal text-2xl leading-normal font-bold text-slate-900 dark:text-white">
              Pertanyaan yang Sering Diajukan
            </h2>
            <p className="text-slate-400 max-w-xl mx-auto text-base">
              Temukan jawaban atas pertanyaan umum terkait platform dan layanan kami.
            </p>
          </div>

          <ContentState error={faqResult.error} empty={faqs.length===0} label="FAQ" />
          <TechwindFaqSection faqs={faqs} />
        </div>
      </section>
    </div>
  );
}
