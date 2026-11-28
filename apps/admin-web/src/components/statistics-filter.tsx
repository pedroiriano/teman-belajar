"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { CubaSelect2 } from "@/components/cuba-select2";

export function StatisticsFilter() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const currentDays = searchParams.get("days") || "30";

  const handleChange = (days: string) => {
    const params = new URLSearchParams(searchParams.toString());
    params.set("days", days);
    router.push(`?${params.toString()}`);
  };

  return (
    <div className="flex items-center gap-3">
      <label htmlFor="days-filter" className="text-sm font-medium text-slate-600 dark:text-slate-400 shrink-0">
        Rentang Waktu:
      </label>
      <div className="w-48">
        <CubaSelect2
          id="days-filter"
          value={currentDays}
          onChange={handleChange}
          options={[
            { value: "1", label: "1 Hari Terakhir" },
            { value: "7", label: "7 Hari Terakhir" },
            { value: "30", label: "30 Hari Terakhir" },
            { value: "90", label: "3 Bulan Terakhir" },
            { value: "180", label: "6 Bulan Terakhir" },
            { value: "365", label: "1 Tahun Terakhir" },
          ]}
          clearable={false}
        />
      </div>
    </div>
  );
}
