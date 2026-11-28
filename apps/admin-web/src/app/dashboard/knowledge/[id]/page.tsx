"use client";

import { useEffect } from "react";
import { useParams, useRouter } from "next/navigation";

export default function KnowledgeDetailRedirect() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();

  useEffect(() => {
    if (id) {
      router.replace(`/dashboard/knowledge?id=${encodeURIComponent(id)}`);
    } else {
      router.replace("/dashboard/knowledge");
    }
  }, [id, router]);

  return (
    <div className="flex h-64 items-center justify-center text-xs font-semibold text-slate-500">
      Memuat artikel pengetahuan ke workspace...
    </div>
  );
}
