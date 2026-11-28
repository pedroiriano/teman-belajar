"use client";

import { useEffect, useTransition } from "react";
import { usePathname, useRouter } from "next/navigation";
import { adminDataRefreshEvent, canRefreshAdminData } from "@/hooks/use-admin-live-data";

export function AdminDataRefresh() {
  const router = useRouter();
  const pathname = usePathname();
  const [pending, startTransition] = useTransition();
  useEffect(() => {
    if (!pathname.startsWith("/dashboard")) return;
    let lastRefresh = Date.now();
    const refresh = () => {
      if (!canRefreshAdminData() || Date.now() - lastRefresh < 3000) return;
      lastRefresh = Date.now();
      window.dispatchEvent(new Event(adminDataRefreshEvent));
      startTransition(() => router.refresh());
    };
    const interval = window.setInterval(refresh, 30000);
    window.addEventListener("focus", refresh);
    document.addEventListener("visibilitychange", refresh);
    window.addEventListener("notifications:refresh", refresh);
    return () => {
      window.clearInterval(interval);
      window.removeEventListener("focus", refresh);
      document.removeEventListener("visibilitychange", refresh);
      window.removeEventListener("notifications:refresh", refresh);
    };
  }, [pathname, router]);
  return <button type="button" className="admin-button-secondary text-xs" disabled={pending} title="Pembaruan otomatis setiap 30 detik saat tab aktif; dijeda ketika mengisi editor atau dialog." onClick={() => {
    if (!canRefreshAdminData()) return;
    window.dispatchEvent(new Event(adminDataRefreshEvent));
    startTransition(() => router.refresh());
  }}>{pending ? "Memuat data…" : "Perbarui data · otomatis 30 dtk"}</button>;
}
