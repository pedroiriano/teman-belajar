import Link from "next/link";
import { AdminIcon } from "@/components/admin-icon";
import type { ContentChangeType } from "@/lib/content-change-types";

export function ContentChangeRequestLink({ entityType, entityId }: { entityType: ContentChangeType; entityId?: string | number }) {
  const query = new URLSearchParams({ entity_type: entityType });
  if (entityId) query.set("entity_id",String(entityId));
  return <div className="admin-card flex flex-wrap items-center justify-between gap-3 p-4">
    <div><p className="font-bold">Permintaan Perubahan Data</p><p className="admin-page-copy text-sm">Ajukan rincian perubahan kepada Portal Administrator. Pengajuan tidak langsung membuka atau mengubah data.</p></div>
    <Link href={`/dashboard/content-change-requests?${query}`} target="_blank" rel="noopener noreferrer" prefetch={false} className="admin-button-secondary inline-flex items-center gap-2"><AdminIcon name="edit" className="h-4 w-4" />Minta Ubah Informasi Utama</Link>
  </div>;
}
