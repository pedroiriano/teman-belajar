"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

export default function CreateNewsRedirect() {
  const router = useRouter();

  useEffect(() => {
    router.replace("/dashboard/news?create=true");
  }, [router]);

  return (
    <div className="flex h-64 items-center justify-center text-xs font-semibold text-slate-500">
      Mengalihkan ke editor berita...
    </div>
  );
}
