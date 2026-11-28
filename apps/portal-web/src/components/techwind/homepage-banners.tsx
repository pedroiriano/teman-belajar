"use client";

import { useEffect, useState } from "react";
import { TechwindHeroSlider, type TechwindHeroSlide } from "./hero-slider";

export function HomepageBanners({ initialSlides }: { initialSlides: TechwindHeroSlide[] }) {
  const [slides, setSlides] = useState(initialSlides);
  const [source, setSource] = useState(initialSlides);
  if (source !== initialSlides) { setSource(initialSlides); setSlides(initialSlides); }

  useEffect(() => {
    let disposed = false;
    let pending = false;
    let controller: AbortController | undefined;
    const refresh = async () => {
      if (document.visibilityState !== "visible" || pending) return;
      pending = true;
      controller = new AbortController();
      const timeout = window.setTimeout(() => controller?.abort(), 8_000);
      try {
        const response = await fetch("/api/banners", { cache: "no-store", signal: controller.signal });
        if (!response.ok) throw new Error("Banner unavailable");
        const payload = await response.json();
        if (!Array.isArray(payload.slides)) throw new Error("Invalid banner response");
        if (!disposed) setSlides(payload.slides);
      } catch {
        // Never keep a previously active banner when its current eligibility cannot be verified.
        if (!disposed) setSlides([]);
      } finally { window.clearTimeout(timeout); pending = false; }
    };
    void refresh();
    const timer = window.setInterval(() => void refresh(), 15_000);
    window.addEventListener("focus", refresh);
    document.addEventListener("visibilitychange", refresh);
    return () => {
      disposed = true; controller?.abort(); window.clearInterval(timer);
      window.removeEventListener("focus", refresh);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, []);

  // Preserve contrast behind the fixed homepage navigation without inventing another banner.
  return slides.length ? <TechwindHeroSlider slides={slides} /> : <div className="h-24 bg-slate-950" aria-hidden="true" data-banner-state="empty" />;
}
