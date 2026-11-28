import { publicBannerSlides } from "@/lib/public-banner-model";

export async function getActiveBanners() {
  const apiBase = process.env.PORTAL_API_INTERNAL_URL || "http://api:8080";
  const response = await fetch(`${apiBase}/api/v1/banners`, {
    cache: "no-store", signal: AbortSignal.timeout(8_000),
  });
  if (!response.ok) throw new Error("Banner service unavailable");
  return publicBannerSlides(await response.json());
}
