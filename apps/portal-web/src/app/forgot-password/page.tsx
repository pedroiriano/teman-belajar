import {PageHero} from "@/components/techwind";
import {PasswordRecovery} from "@/components/password-recovery";
export default async function ForgotPasswordPage(){
 const features=await fetch(`${process.env.PORTAL_API_INTERNAL_URL||"http://api:8080"}/api/v1/account/security-features`,{cache:"no-store",signal:AbortSignal.timeout(10000)}).then(response=>response.ok?response.json():null).catch(()=>null);
 return <div><PageHero title="Pemulihan Kata Sandi" eyebrow="Keamanan Akun" description="Pulihkan akses akun Teman Belajar melalui layanan SSO."/><div className="portal-container py-10"><section className="portal-surface p-6"><PasswordRecovery available={!!features?.email&&!!features?.reset_password}/></section></div></div>;
}
