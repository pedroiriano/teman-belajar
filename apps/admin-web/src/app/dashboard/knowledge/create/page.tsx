"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

export default function CreateKnowledgeRedirect() {
  const router = useRouter();

  useEffect(() => {
    router.replace("/dashboard/knowledge?create=true");
  }, [router]);

  return (
    <div className="flex h-64 items-center justify-center text-xs font-semibold text-slate-500">
      Mengalihkan ke editor pengetahuan...
    </div>
  );
}
