"use client";

import { useEffect, useRef, useTransition } from "react";
import { useRouter } from "next/navigation";

/** Refresh server-owned learning data after returning from the Moodle tab. */
export function LearningProgressRefresh() {
  const router = useRouter();
  const lastRefresh = useRef(0);
  const [pending, startTransition] = useTransition();

  useEffect(() => {
    lastRefresh.current = Date.now();
    const refresh = () => {
      if (document.visibilityState !== "visible" || Date.now() - lastRefresh.current < 2000) return;
      lastRefresh.current = Date.now();
      startTransition(() => router.refresh());
    };
    window.addEventListener("focus", refresh);
    document.addEventListener("visibilitychange", refresh);
    return () => {
      window.removeEventListener("focus", refresh);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, [router]);

  return <button type="button" className="portal-button-secondary mt-3" disabled={pending} aria-busy={pending}
    onClick={() => { lastRefresh.current = Date.now(); startTransition(() => router.refresh()); }}>
    {pending ? "Memperbarui progres…" : "Perbarui progres Moodle"}
  </button>;
}
