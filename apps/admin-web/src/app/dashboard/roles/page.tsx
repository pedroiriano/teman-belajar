import { getServerSession } from "next-auth/next";
import { authOptions } from "@/lib/auth";
import { redirect } from "next/navigation";
import { getRolePoliciesAction } from "@/app/actions/rbac";
import { AdminDataError } from "@/components/admin-data-error";
import { CubaRbacManager } from "@/components/rbac/cuba-rbac-manager";

export default async function RolesManagementPage() {
  const session = await getServerSession(authOptions);
  const roles = session?.roles || [];
  const isAdmin = roles.includes("Portal Administrator") || roles.includes("Super Administrator");

  if (!isAdmin) {
    redirect("/dashboard");
  }

  let rolePolicies;
  try{rolePolicies=await getRolePoliciesAction();}catch(error){return <AdminDataError error={error instanceof Error?error.message:"Kebijakan tidak tersedia"}/>;}

  return (
    <div className="admin-page space-y-8">
      {/* Header */}
      <header className="admin-page-header">
        <div>
          <p className="admin-kicker">OTORISASI GRANULAR</p>
          <h1 className="admin-page-title">Peran & Izin Akses</h1>
          <p className="admin-page-copy">
            Kelola kebijakan persisten peran SSO yang sudah ada. Kebijakan membatasi akses server; pemberian izin tetap mengikuti kewenangan domain. Template kustom tidak otomatis membuat atau menetapkan peran SSO.
          </p>
        </div>
      </header>

      {/* RBAC Manager */}
      <CubaRbacManager initialRoles={rolePolicies} />
    </div>
  );
}
