"use client";

import { useEffect } from "react";
import { useParams, useRouter } from "next/navigation";

export default function NewsDetailRedirect() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();

  useEffect(() => {
    if (id) {
      router.replace(`/dashboard/news?id=${encodeURIComponent(id)}`);
    } else {
      router.replace("/dashboard/news");
    }
  }, [id, router]);

  return (
    <div className="flex h-64 items-center justify-center text-xs font-semibold text-slate-500">
      Memuat berita ke workspace...
    </div>
  );
}
