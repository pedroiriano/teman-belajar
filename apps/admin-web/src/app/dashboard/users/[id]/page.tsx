import {AccountLifecyclePanel} from "@/components/account-lifecycle-panel";
import {accountSecurityRequest} from "@/lib/account-security-api";
import { requireAccountAdministrator, isAccountAdministrator, accountUserId } from "@/lib/account-management";
import { redirect } from "next/navigation";
import { kcAdminFetch } from "@/lib/keycloak-admin";
import { toggleUserAction, updateUserProfileAction, updateUserRolesAction, requirePasswordChangeAction } from "@/app/actions/users";
import Link from "next/link";
import { KeycloakUser, KeycloakRole, PRODUCT_ROLES } from "@/types/user";
import { AdminIcon } from "@/components/admin-icon";

export default async function UserDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const session = await requireAccountAdministrator();
  const roles = session?.roles || [];
  const hasAccess = roles.some((role: string) => ["Portal Administrator", "Super Administrator"].includes(role));
  const isPortalAdmin = isAccountAdministrator(roles);

  if (!hasAccess) {
    redirect("/dashboard");
  }

  const { id:rawId } = await params;
  const id=accountUserId(rawId);
  
  // Fetch user details
  const userRes = await kcAdminFetch(`/users/${id}`);
  if (!userRes.ok) throw new Error("Failed to fetch user");
  const user: KeycloakUser = await userRes.json();

  const availableRoles: KeycloakRole[] = PRODUCT_ROLES.map((name) => ({ id: name, name }));

  // Fetch current user roles
  const currentRolesRes = await kcAdminFetch(`/users/${id}/role-mappings/realm`);
  if (!currentRolesRes.ok) throw new Error("Peran akun belum dapat dimuat.");
  const currentRoles: KeycloakRole[] = await currentRolesRes.json();
  const currentRoleNames = currentRoles.map(r => r.name);

  // Bind actions
  const toggleUser = toggleUserAction.bind(null, id, !user.enabled);
  const updateProfile = updateUserProfileAction.bind(null, id);
  const updateRoles = updateUserRolesAction.bind(null, id);
  const requirePasswordChange=requirePasswordChangeAction.bind(null,id);
  const securityState=await accountSecurityRequest(id);

  return (
    <div className="admin-page">
      <div>
        <div className="admin-page-header">
          <div>
            <div className="flex items-center gap-2 text-sm text-slate-500 mb-2 font-medium">
              <Link href="/dashboard/users" className="hover:text-sky-600 transition-colors">Manajemen Pengguna</Link>
              <span>/</span>
              <span>Detail Pengguna</span>
            </div>
            <p className="admin-kicker">PROFIL PENGGUNA</p>
            <h1 className="admin-page-title">
              {[user.firstName, user.lastName].filter(Boolean).join(" ") || user.username}
            </h1>
          </div>
          {isPortalAdmin && (
            <form action={toggleUser}>
              <button 
                type="submit"
                disabled={user.enabled && session.actorId?.toLowerCase() === id}
                className="admin-button-secondary inline-flex items-center gap-2"
              >
                <AdminIcon name={user.enabled ? "x" : "check"} className="h-4 w-4" />
                {user.enabled ? "Nonaktifkan Akun" : "Aktifkan Akun"}
              </button>
            </form>
          )}
        </div>

        {isPortalAdmin&&<section className="admin-card mb-6 space-y-3 p-5"><h2 className="font-bold">Keamanan Kata Sandi</h2><p className="admin-page-copy">Minta pengguna membuat kata sandi baru saat masuk berikutnya melalui SSO. Kata sandi lama tidak dibaca atau ditampilkan.</p>{user.requiredActions?.includes("UPDATE_PASSWORD") && <p role="status" className="admin-page-copy">Permintaan tersimpan: pengguna wajib mengganti kata sandi saat login berikutnya.</p>}<form action={requirePasswordChange}><button type="submit" className="admin-button-secondary" disabled={user.requiredActions?.includes("UPDATE_PASSWORD")}>Wajibkan Ubah Kata Sandi Saat Login Berikutnya</button></form></section>}
        <AccountLifecyclePanel id={id} state={securityState} isOwnAccount={session.actorId?.toLowerCase()===id}/>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="md:col-span-1">
            <div className="admin-card p-6">
              <h3 className="text-lg font-black text-slate-900 dark:text-white mb-4 border-b border-slate-100 pb-3 dark:border-slate-800">Informasi Akun</h3>
              <dl className="space-y-4">
                <div>
                  <dt className="text-xs font-bold uppercase tracking-wider text-slate-500">Nama Pengguna</dt>
                  <dd className="mt-1 text-sm font-medium text-slate-900 dark:text-white">{user.username}</dd>
                </div>
                <div>
                  <dt className="text-xs font-bold uppercase tracking-wider text-slate-500">Email</dt>
                  <dd className="mt-1 text-sm font-medium text-slate-900 dark:text-white">{user.email || "-"}</dd>
                </div>
                <div>
                  <dt className="text-xs font-bold uppercase tracking-wider text-slate-500">Status</dt>
                  <dd className="mt-1">
                    <span className={`cuba-badge ${
                      user.enabled ? "cuba-badge-success" : "cuba-badge-danger"
                    }`}>
                      {user.enabled ? "Aktif" : "Nonaktif"}
                    </span>
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-bold uppercase tracking-wider text-slate-500">Bergabung Sejak</dt>
                  <dd className="mt-1 text-sm font-medium text-slate-900">
                    {user.createdTimestamp ? new Date(user.createdTimestamp).toLocaleDateString("id-ID") : "-"}
                  </dd>
                </div>
              </dl>
            </div>
          </div>

          <div className="md:col-span-2">
            <div className="admin-form-card mb-6">
              <div className="admin-form-header">
                <div>
                  <h3 className="font-black text-slate-900">Edit Profil</h3>
                  <p className="mt-1 text-sm text-slate-500">Perbarui identitas pengguna tanpa mengubah username permanen.</p>
                </div>
              </div>
              <form action={updateProfile}>
                <div className="admin-form-body space-y-6">
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
                    <div>
                      <label htmlFor="firstName" className="admin-label">Nama Depan *</label>
                      <input id="firstName" name="firstName" type="text" required maxLength={255} defaultValue={user.firstName || ""} disabled={!isPortalAdmin} className="admin-input" />
                    </div>
                    <div>
                      <label htmlFor="lastName" className="admin-label">Nama Belakang *</label>
                      <input id="lastName" name="lastName" type="text" required maxLength={255} defaultValue={user.lastName || ""} disabled={!isPortalAdmin} className="admin-input" />
                    </div>
                  </div>
                  <div>
                    <label htmlFor="email" className="admin-label">Email *</label>
                    <input id="email" name="email" type="email" required maxLength={320} defaultValue={user.email || ""} disabled={!isPortalAdmin} className="admin-input" />
                  </div>
                </div>
                {isPortalAdmin && (
                  <div className="admin-form-footer">
                    <button type="submit" className="admin-button">Simpan Profil</button>
                  </div>
                )}
              </form>
            </div>

            <div className="admin-form-card">
              <div className="admin-form-header">
                <h3 className="font-black text-slate-900">Kelola Role</h3>
              </div>
              <form action={updateRoles}>
                <div className="admin-form-body">
                  {!!securityState.leases.length&&<p className="admin-page-copy mb-3">Batalkan akses sementara terlebih dahulu sebelum mengubah pemetaan peran permanen.</p>}
                  <p className="text-sm text-slate-500 mb-4">Centang role yang ingin diberikan kepada pengguna ini.</p>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  {availableRoles.map(role => (
                    <div key={role.id} className="admin-choice-card" data-selected={currentRoleNames.includes(role.name)}>
                      <div className="flex items-center h-5 mt-0.5">
                        <input
                          id={`role-${role.id}`}
                          name="roles"
                          value={role.name}
                          type="checkbox"
                          defaultChecked={currentRoleNames.includes(role.name)}
                          disabled={!isPortalAdmin||!!securityState.leases.length}
                          className="admin-checkbox"
                        />
                      </div>
                      <div className="ml-3 text-sm">
                        <label htmlFor={`role-${role.id}`} className={`font-medium text-slate-900 ${!isPortalAdmin ? 'opacity-70' : ''}`}>
                          {role.name}
                        </label>
                        {role.description && (
                          <p className={`text-slate-500 mt-0.5 ${!isPortalAdmin ? 'opacity-70' : ''}`}>{role.description}</p>
                        )}
                      </div>
                    </div>
                  ))}
                  </div>
                </div>
                {isPortalAdmin && (
                  <div className="admin-form-footer">
                    <button
                      type="submit"
                      className="admin-button"
                    >
                      Simpan Perubahan Role
                    </button>
                  </div>
                )}
              </form>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
