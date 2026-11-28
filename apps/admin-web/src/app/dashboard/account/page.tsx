import { getSecurityFeatures } from "@/lib/account-security-api";
import { getServerSession } from "next-auth/next";
import { redirect } from "next/navigation";
import { authOptions } from "@/lib/auth";
import { AccountSecurityActions } from "@/components/account-security-actions";

export default async function AccountPage() {
  const session=await getServerSession(authOptions);
  if(!session)redirect("/api/auth/signin?callbackUrl=/dashboard/account");
  const features=await getSecurityFeatures();
  const issuer=process.env.KEYCLOAK_ISSUER||"http://keycloak.teman-belajar.localhost:8181/realms/teman-belajar";
  const consoleUrl=`${issuer.replace(/\/$/,"")}/account/`;
  return <div className="admin-page space-y-6"><header className="admin-page-header"><div><p className="admin-kicker">Akun pribadi</p><h1 className="admin-page-title">Profil & Keamanan Akun</h1><p className="admin-page-copy">Kelola profil dan kredensial akun SSO yang digunakan pada Portal, Admin, dan Moodle.</p></div></header><section className="admin-card space-y-5 p-6"><dl className="grid gap-4 sm:grid-cols-2"><div><dt className="admin-page-copy">Nama</dt><dd className="font-bold">{session.user?.name||"—"}</dd></div><div><dt className="admin-page-copy">Email</dt><dd className="break-words">{session.user?.email||"—"}</dd></div><div><dt className="admin-page-copy">Hak akses sesi ini</dt><dd>{session.roles?.join(", ")||"Tidak ada peran Admin"}</dd></div></dl><AccountSecurityActions consoleUrl={consoleUrl} features={features}/></section><section className="admin-card p-5"><h2 className="font-bold">Perubahan Hak Akses</h2><p className="admin-page-copy mt-2">Penetapan peran dilakukan oleh Administrator melalui Pengguna & Profil. Hak akses baru mengikuti token/sesi SSO terbaru; masuk ulang bila peran akun baru saja berubah.</p></section></div>;
}
