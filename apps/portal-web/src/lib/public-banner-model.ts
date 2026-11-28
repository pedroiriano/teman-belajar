import type { TechwindHeroSlide } from "@/components/techwind/hero-slider";

function safeUrl(value: unknown): string {
  if (typeof value !== "string" || /[\s\\\u0000-\u001f]/.test(value)) return "";
  if (value.startsWith("/") && !value.startsWith("//")) return value;
  try {
    const url = new URL(value);
    return ["http:", "https:"].includes(url.protocol) && !url.username && !url.password ? url.href : "";
  } catch { return ""; }
}

export function publicBannerSlides(payload: unknown): TechwindHeroSlide[] {
  if (!payload || typeof payload !== "object" || !("data" in payload) || !Array.isArray(payload.data)) {
    throw new Error("Invalid banner response");
  }
  return payload.data.filter((item): item is Record<string, unknown> => !!item && typeof item === "object" && item.is_active === true)
    .sort((a, b) => Number(a.sort_order || 0) - Number(b.sort_order || 0))
    .slice(0, 3)
    .flatMap(item => {
      const title = typeof item.title === "string" ? item.title.trim() : "";
      const source = safeUrl(item.image_url);
      if (!title || !source) return [];
      const mediaPath = source.match(/^(?:https?:\/\/[^/]+)?(\/api\/v1\/media\/[0-9a-f-]{36}\/content)$/i);
      return [{
        id: String(item.id || source), image: mediaPath?.[1] || source, title,
        description: typeof item.description === "string" ? item.description : "",
        ctaLabel: typeof item.cta_label === "string" && item.cta_label.trim() ? item.cta_label : "Pelajari Lebih Lanjut",
        ctaHref: safeUrl(item.cta_href) || "/catalog",
        align: item.align === "center" || item.align === "right" ? item.align : "left",
      }];
    });
}
