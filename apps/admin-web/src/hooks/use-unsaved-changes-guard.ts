"use client";

import { useEffect, useCallback } from "react";

export interface UseUnsavedChangesGuardOptions {
  isDirty: boolean;
  message?: string;
}

const DEFAULT_MESSAGE =
  "Anda memiliki perubahan data formulir yang belum disimpan ke server. Jika Anda berpindah atau meninggalkan halaman ini, draf perubahan Anda dapat hilang. Apakah Anda yakin ingin tetap berpindah halaman?";

export function useUnsavedChangesGuard({
  isDirty,
  message = DEFAULT_MESSAGE,
}: UseUnsavedChangesGuardOptions) {
  // 1. Browser unload / refresh / close guard
  useEffect(() => {
    if (!isDirty) return;

    const handleBeforeUnload = (event: BeforeUnloadEvent) => {
      event.preventDefault();
      event.returnValue = message;
      return message;
    };

    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => {
      window.removeEventListener("beforeunload", handleBeforeUnload);
    };
  }, [isDirty, message]);

  // 2. In-app SPA navigation guard (Next.js Link or anchor tags)
  useEffect(() => {
    if (!isDirty) return;

    const handleAnchorClick = (event: MouseEvent) => {
      const anchor = (event.target as HTMLElement).closest("a");
      if (!anchor) return;

      const href = anchor.getAttribute("href");
      if (!href) return;

      // Ignore hash links, javascript:, or blank target
      if (
        href.startsWith("#") ||
        href.startsWith("javascript:") ||
        anchor.target === "_blank"
      ) {
        return;
      }

      try {
        const targetUrl = new URL(anchor.href, window.location.href);
        const currentUrl = new URL(window.location.href);

        // If clicking a link that leads to a different path or different query
        if (
          targetUrl.pathname !== currentUrl.pathname ||
          targetUrl.search !== currentUrl.search
        ) {
          const confirmed = window.confirm(message);
          if (!confirmed) {
            event.preventDefault();
            event.stopPropagation();
          }
        }
      } catch {
        // In case of invalid URL, ignore
      }
    };

    // Capture phase intercepts before Next.js Link router event
    document.addEventListener("click", handleAnchorClick, { capture: true });
    return () => {
      document.removeEventListener("click", handleAnchorClick, { capture: true });
    };
  }, [isDirty, message]);

  // 3. Helper function for internal tab switching or custom action triggers
  const confirmLeave = useCallback(
    (customMessage?: string) => {
      if (!isDirty) return true;
      return window.confirm(customMessage || message);
    },
    [isDirty, message]
  );

  return { confirmLeave };
}
