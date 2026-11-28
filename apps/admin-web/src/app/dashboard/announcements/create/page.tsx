"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

export default function CreateAnnouncementRedirect() {
  const router = useRouter();

  useEffect(() => {
    router.replace("/dashboard/announcements?create=true");
  }, [router]);

  return (
    <div className="flex h-64 items-center justify-center text-xs font-semibold text-slate-500">
      Mengalihkan ke editor pengumuman...
    </div>
  );
}
