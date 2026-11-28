"use client";

import { useEffect, useRef } from "react";

export const adminDataRefreshEvent = "admin:data-refresh";

// Refresh lists only while the user is not filling an editor or a dialog.
export function canRefreshAdminData() {
  if (document.visibilityState !== "visible") return false;
  if (document.activeElement?.closest("input,textarea,select,[contenteditable=true]")) return false;
  return !Array.from(document.querySelectorAll("form,[role=dialog]:not(#admin-notification-panel),[aria-modal=true]"))
    .some(element => element.getClientRects().length > 0);
}

export function useAdminLiveData(reload: () => Promise<unknown>, enabled = true) {
  const running = useRef(false);
  useEffect(() => {
    const refresh = () => {
      if (!enabled || running.current || !canRefreshAdminData()) return;
      running.current = true;
      void reload().catch(() => undefined).finally(() => { running.current = false; });
    };
    window.addEventListener(adminDataRefreshEvent, refresh);
    return () => window.removeEventListener(adminDataRefreshEvent, refresh);
  }, [reload, enabled]);
}
