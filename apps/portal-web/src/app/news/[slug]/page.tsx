import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import type { Metadata } from "next";
import { MarkdownRenderer, extractMarkdownHeadings } from "@/components/markdown-renderer";
import { EditorialCard, EditorialDetailHero, RelatedContentSection, formatDate } from "@/components/techwind";
import { PortalIcon } from "@/components/portal-icon";
import { StructuredData } from "@/components/structured-data";
import { absolutePublicUrl, metadataFromSEO, type PublicSEO } from "@/lib/discovery/types";

async function getNewsBySlug(slug: string) {
  const API_BASE = process.env.PORTAL_API_INTERNAL_URL;
  if (!API_BASE) throw new Error("Missing PORTAL_API_INTERNAL_URL");

  const res = await fetch(`${API_BASE}/api/v1/news/${encodeURIComponent(slug)}`, {
    cache: "no-store", redirect: "manual"
  });
  if (res.status === 301 || res.status === 308) { const location = res.headers.get("location"); if (location?.startsWith("/news/")) permanentRedirect(location); }
  if (!res.ok) {
    if (res.status === 404) {
      return null;
    }
    throw new Error('Failed to fetch news');
  }
  return res.json();
}

async function getRelatedNews(currentSlug: string): Promise<Array<{ id: string; slug: string; title: string; excerpt?: string; published_at?: string }>> {
  const apiBase = process.env.PORTAL_API_INTERNAL_URL;
  if (!apiBase) return [];
  try {
    const res = await fetch(`${apiBase}/api/v1/news?page=1&page_size=4`, { next: { revalidate: 60 } });
    if (!res.ok) return [];
    const payload = await res.json();
    const list = Array.isArray(payload.data) ? payload.data : [];
    return list.filter((item: { slug: string }) => item.slug !== currentSlug).slice(0, 3);
  } catch {
    return [];
  }
}

type NewsDetail = { id: string; slug: string; title: string; excerpt?: string; body: string; published_at?: string; updated_at: string; seo?: PublicSEO };

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params; const news = await getNewsBySlug(slug) as NewsDetail | null;
  if (!news) return { title: "Berita tidak ditemukan", robots: { index: false, follow: false } };
  return metadataFromSEO(news.seo, { title: news.title, description: news.excerpt, canonical: `/news/${news.slug}` });
}

export default async function NewsDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const [news, related] = await Promise.all([
    getNewsBySlug(slug) as Promise<NewsDetail | null>,
    getRelatedNews(slug),
  ]);

  if (!news) {
    notFound();
  }

  const canonical = absolutePublicUrl(news.seo?.canonical_path || `/news/${news.slug}`);
  const headings = extractMarkdownHeadings(news.body || "");
  const readingTime = Math.max(1, Math.ceil((news.body || "").trim().split(/\s+/).filter(Boolean).length / 200));

  return <article className="pb-16">
    <StructuredData value={{ "@context": "https://schema.org", "@type": "NewsArticle", headline: news.title, description: news.seo?.description || news.excerpt || undefined, datePublished: news.published_at, dateModified: news.seo?.updated_at || news.updated_at, mainEntityOfPage: canonical, image: news.seo?.open_graph_image_url ? absolutePublicUrl(news.seo.open_graph_image_url) : undefined, publisher: { "@type": "Organization", name: "Teman Belajar", url: absolutePublicUrl("/") } }} />
    <StructuredData value={{ "@context": "https://schema.org", "@type": "BreadcrumbList", itemListElement: [{ "@type": "ListItem", position: 1, name: "Beranda", item: absolutePublicUrl("/") }, { "@type": "ListItem", position: 2, name: "Berita", item: absolutePublicUrl("/news") }, { "@type": "ListItem", position: 3, name: news.title, item: canonical }] }} />
    <EditorialDetailHero eyebrow="Berita Teman Belajar" title={news.title} summary={news.excerpt || "Informasi dan kabar terbaru Teman Belajar."} breadcrumbs={[{ href: "/", label: "Beranda" }, { href: "/news", label: "Berita" }, { label: "Detail" }]} meta={<><span className="inline-flex items-center gap-2"><PortalIcon name="calendar" className="h-4 w-4 text-teal-300" />Terbit {formatDate(news.published_at)}</span><span className="inline-flex items-center gap-2"><PortalIcon name="book" className="h-4 w-4 text-teal-300" />{readingTime} menit baca</span></>} visual="news" />

    <div className="portal-container relative -mt-10 pb-4">
      <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_18rem] lg:items-start">
        <div className="min-w-0">
          {headings.length > 0 ? (
            <details className="portal-card mb-5 p-4 lg:hidden">
              <summary className="flex cursor-pointer list-none items-center justify-between font-bold text-slate-900 dark:text-white">
                <span>Daftar isi berita</span>
                <span className="text-xs font-normal text-primary">{readingTime} mnt baca</span>
              </summary>
              <ol className="mt-4 space-y-2 border-t border-slate-100 pt-3 text-sm dark:border-slate-800">
                {headings.map((heading) => (
                  <li key={heading.id} className={heading.level === 3 ? "pl-4 text-xs" : ""}>
                    <a href={`#${heading.id}`} className="text-primary hover:underline">
                      {heading.text}
                    </a>
                  </li>
                ))}
              </ol>
            </details>
          ) : null}

          <div id="isi-berita" className="portal-card p-6 sm:p-10 lg:p-12">
            <Link href="/news" className="inline-flex items-center gap-2 text-sm font-bold text-primary transition-colors hover:text-primary-700">
              <span aria-hidden="true">←</span>Kembali ke Berita
            </Link>
            <div className="mt-8 border-t border-slate-200 pt-8 dark:border-slate-800">
              <MarkdownRenderer content={news.body || ""} />
            </div>
            {(news.seo?.category || news.seo?.tags?.length) ? (
              <footer className="mt-10 border-t border-slate-200 pt-6 dark:border-slate-800">
                <div className="flex flex-wrap gap-2">
                  {news.seo.category && <Link href={`/categories/${news.seo.category.slug}`} className="portal-badge">{news.seo.category.name}</Link>}
                  {(news.seo.tags || []).map((tag) => <Link key={tag.id} href={`/tags/${tag.slug}`} className="portal-filter">#{tag.name}</Link>)}
                </div>
              </footer>
            ) : null}
          </div>
        </div>

        <aside className="hidden lg:block lg:self-stretch" aria-label="Daftar isi dan info berita">
          <div className="sticky top-24 space-y-5 max-h-[calc(100vh-7rem)] overflow-y-auto">
            <div className="portal-card p-5">
              <p className="portal-eyebrow">Dalam berita</p>
              <h2 className="mt-1 font-bold text-slate-900 dark:text-white">Daftar isi</h2>
              {headings.length > 0 ? (
                <ol className="mt-4 space-y-2.5 text-sm">
                  {headings.map((heading) => (
                    <li key={heading.id} className={heading.level === 3 ? "pl-3 text-xs" : ""}>
                      <a href={`#${heading.id}`} className="text-slate-600 transition hover:text-primary dark:text-slate-400 dark:hover:text-primary">
                        {heading.text}
                      </a>
                    </li>
                  ))}
                </ol>
              ) : (
                <ol className="mt-4 space-y-2.5 text-sm">
                  <li>
                    <a href="#isi-berita" className="text-slate-600 transition hover:text-primary dark:text-slate-400 dark:hover:text-primary">
                      Isi utama berita
                    </a>
                  </li>
                </ol>
              )}
            </div>

            <div className="portal-card p-5">
              <p className="portal-eyebrow">Informasi Berita</p>
              <ul className="mt-4 space-y-3 text-xs">
                <li className="flex items-center gap-2.5 text-slate-600 dark:text-slate-400">
                  <PortalIcon name="calendar" className="h-4 w-4 shrink-0 text-primary" />
                  <span>Terbit: <strong className="text-slate-900 dark:text-white">{formatDate(news.published_at)}</strong></span>
                </li>
                <li className="flex items-center gap-2.5 text-slate-600 dark:text-slate-400">
                  <PortalIcon name="book" className="h-4 w-4 shrink-0 text-primary" />
                  <span>Estimasi: <strong className="text-slate-900 dark:text-white">{readingTime} menit baca</strong></span>
                </li>
              </ul>
            </div>
          </div>
        </aside>
      </div>
    </div>
    {related && related.length > 0 ? (
      <RelatedContentSection
        eyebrow="Kabar Lainnya"
        title="Berita Terkait Lainnya"
        viewAllHref="/news"
        viewAllLabel="Lihat Semua Berita →"
      >
        {related.map((item) => (
          <EditorialCard
            key={item.id}
            href={`/news/${item.slug}`}
            title={item.title}
            summary={item.excerpt}
            label="Berita"
            dateLabel={formatDate(item.published_at)}
            actionLabel="Baca berita"
            icon="news"
          />
        ))}
      </RelatedContentSection>
    ) : null}
  </article>;
}
