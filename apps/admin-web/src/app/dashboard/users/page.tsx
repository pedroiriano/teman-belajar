import { requireAccountAdministrator, isAccountAdministrator } from "@/lib/account-management";
import { redirect } from "next/navigation";
import { kcAdminFetch } from "@/lib/keycloak-admin";
import Link from "next/link";
import type { KeycloakUser } from "@/types/user";
import { AdminDataTable } from "@/components/admin-data-table";
import { AdminPagination } from "@/components/admin-pagination";

export default async function UsersPage({searchParams}:{searchParams:Promise<Record<string,string|undefined>>}) {
  const session = await requireAccountAdministrator();
  const roles = session?.roles || [];
  const hasAccess = roles.some((role: string) => ["Portal Administrator", "Super Administrator"].includes(role));
  const isPortalAdmin = isAccountAdministrator(roles);

  if (!hasAccess) {
    redirect("/dashboard");
  }

  const params=await searchParams;
  const page=Math.max(1,Math.min(1000000,Math.floor(Number(params.page))||1));
  const pageSize=[10,20,50,100].includes(Number(params.page_size))?Number(params.page_size):20;
  const query=(params.q||"").trim().slice(0,200);
  const status=params.status==="active"||params.status==="inactive"?params.status:"all";
  const filter=new URLSearchParams();
  if(query)filter.set("search",query);
  if(status!=="all")filter.set("enabled",String(status==="active"));
  const listQuery=new URLSearchParams(filter);listQuery.set("first",String((page-1)*pageSize));listQuery.set("max",String(pageSize));
  const [res,countResponse]=await Promise.all([kcAdminFetch(`/users?${listQuery}`),kcAdminFetch(`/users/count?${filter}`)]);
  if (!res.ok || !countResponse.ok) {
    throw new Error("Failed to fetch users");
  }
  const users: KeycloakUser[] = await res.json();
  const total:number=await countResponse.json();
  if(!Number.isSafeInteger(total)||total<0)throw new Error("Invalid account pagination response");
  const pages=Math.max(1,Math.ceil(total/pageSize));
  if(page>pages)redirect(`/dashboard/users?${new URLSearchParams({q:query,status,page:String(pages),page_size:String(pageSize)})}`);

  const headerActions = isPortalAdmin ? (
    <Link
      href="/dashboard/users/create"
      className="admin-button !py-2.5 !px-4 shadow-sm font-bold text-xs"
    >
      <span aria-hidden="true">+</span> Tambah pengguna
    </Link>
  ) : undefined;

  return (
    <div className="admin-page space-y-6">
      <div className="admin-page-header flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between border-b border-slate-200/70 dark:border-slate-800 pb-5">
        <div>
          <p className="admin-kicker">Platform</p>
          <h1 className="admin-page-title">Manajemen Pengguna</h1>
          <p className="admin-page-copy">
            Kelola akun, peran otorisasi, dan kredensial pengguna platform Teman Belajar.
          </p>
        </div>
        {headerActions && <div>{headerActions}</div>}
      </div>

      <form action="/dashboard/users" method="get" className="admin-card flex flex-wrap items-end gap-3 p-4">
        <label className="min-w-0 flex-1 text-sm font-bold">Cari akun<input type="search" name="q" defaultValue={query} maxLength={200} className="admin-input mt-1 w-full" placeholder="Nama, username, atau email" /></label>
        <label className="text-sm font-bold">Status akun<select name="status" defaultValue={status} className="admin-input mt-1 block"><option value="all">Semua status</option><option value="active">Aktif</option><option value="inactive">Nonaktif</option></select></label>
        <input type="hidden" name="page_size" value={pageSize}/><button type="submit" className="admin-button">Cari akun</button>
      </form>
      <AdminDataTable
        title="Daftar pengguna"
        description="Akun dan profil pengguna terdaftar dalam sistem IAM"
        titleAlign="center"
        itemCount={users.length}
        total={total}
        searchable={false}
        statusOptions={[]}
        sortScope="page"
        paginationSlot={<AdminPagination page={page} pages={pages} total={total} pageSize={pageSize} pathname="/dashboard/users" query={{q:query,status}} pageSizeOptions={[10,20,50,100]} />}
        headers={[
          { label: "Nama", key: "name" },
          { label: "Nama Pengguna", key: "username" },
          { label: "Email", key: "email" },
          { label: "Status", key: "status" },
          { label: "Dibuat pada", key: "created_at" },
          { label: "Aksi", key: "actions" },
        ]}
        emptyState="Belum ada pengguna terdaftar."
      >
        {users.map((user) => (
          <tr
            key={user.id}
            className="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors"
          >
            <td className="p-4" data-label="Nama">
              <div className="font-semibold text-slate-900 dark:text-slate-100">
                {[user.firstName, user.lastName].filter(Boolean).join(" ") || "-"}
              </div>
            </td>
            <td className="p-4" data-label="Nama Pengguna">
              <div className="text-xs font-mono text-slate-600 dark:text-slate-400">
                {user.username}
              </div>
            </td>
            <td className="p-4 text-xs text-slate-600 dark:text-slate-400" data-label="Email">
              {user.email || "-"}
            </td>
            <td className="p-4" data-label="Status">
              <span
                className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-bold ${
                  user.enabled
                    ? "bg-emerald-100 text-emerald-800 dark:bg-emerald-950/50 dark:text-emerald-300"
                    : "bg-rose-100 text-rose-800 dark:bg-rose-950/50 dark:text-rose-300"
                }`}
              >
                {user.enabled ? "Aktif" : "Nonaktif"}
              </span>
            </td>
            <td
              className="p-4 text-xs text-slate-600 dark:text-slate-400"
              data-label="Dibuat pada"
            >
              {user.createdTimestamp ? new Date(user.createdTimestamp).toLocaleDateString("id-ID") : "-"}
            </td>
            <td className="p-4 text-xs font-semibold" data-label="Aksi">
              <Link
                href={`/dashboard/users/${user.id}`}
                className="font-bold text-sky-700 dark:text-sky-400 hover:underline inline-flex items-center gap-1"
              >
                Buka detail <span aria-hidden="true">→</span>
              </Link>
            </td>
          </tr>
        ))}
      </AdminDataTable>
    </div>
  );
}
