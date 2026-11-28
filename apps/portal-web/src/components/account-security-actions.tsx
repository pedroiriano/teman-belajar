"use client";
import { useState } from "react";
import { signIn } from "next-auth/react";

export function AccountSecurityActions({ consoleUrl, features }: { consoleUrl:string;features?:{otp:boolean;passkey:boolean;email:boolean} }) {
  const [busy,setBusy]=useState(false),[error,setError]=useState("");
  async function open(action:"UPDATE_PROFILE"|"UPDATE_PASSWORD"|"CONFIGURE_TOTP"|"webauthn-register"|"VERIFY_EMAIL") {
    if(busy)return;setBusy(true);setError("");
    try{await signIn("keycloak",{callbackUrl:"/profile?tab=account"},{kc_action:action,max_age:"0"});}
    catch{setBusy(false);setError("Halaman SSO belum dapat dibuka. Coba lagi.");}
  }
  return <div className="space-y-4"><p className="portal-copy">Profil dan kata sandi diperbarui melalui formulir SSO Teman Belajar. Verifikasi akun diperlukan sebelum perubahan. Setelah selesai, Anda kembali ke profil.</p><div className="flex flex-wrap gap-3"><button type="button" className="portal-button-primary" disabled={busy} onClick={()=>void open("UPDATE_PROFILE")}>Ubah Profil</button><button type="button" className="portal-button-secondary" disabled={busy} onClick={()=>void open("UPDATE_PASSWORD")}>Ubah Kata Sandi</button><button type="button" className="portal-button-secondary" disabled={busy||!features?.otp} onClick={()=>void open("CONFIGURE_TOTP")}>Aktifkan OTP / MFA</button><button type="button" className="portal-button-secondary" disabled={busy||!features?.passkey} onClick={()=>void open("webauthn-register")}>Daftarkan Passkey</button><button type="button" className="portal-button-secondary" disabled={busy||!features?.email} onClick={()=>void open("VERIFY_EMAIL")}>Verifikasi Email</button><a href="/forgot-password" className="portal-button-secondary">Lupa Kata Sandi</a><a href={consoleUrl} target="_blank" rel="noopener noreferrer" className="portal-button-secondary">Keamanan & Sesi SSO</a></div>{!features?.email&&<p role="status">Layanan email untuk verifikasi dan pemulihan akun belum tersedia.</p>}<p>Passkey digunakan sebagai faktor kedua pada SSO. Jangan bagikan kode OTP atau kode pemulihan.</p>{busy&&<p role="status">Membuka verifikasi SSO…</p>}{error&&<p role="alert">{error}</p>}</div>;
}
