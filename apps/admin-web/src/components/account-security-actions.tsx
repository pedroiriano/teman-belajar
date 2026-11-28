"use client";
import { useState } from "react";
import { signIn } from "next-auth/react";

export function AccountSecurityActions({ consoleUrl, features }: { consoleUrl: string; features?: {otp:boolean;passkey:boolean;email:boolean} }) {
  const [busy,setBusy]=useState(false),[error,setError]=useState("");
  async function open(action: "UPDATE_PROFILE"|"UPDATE_PASSWORD"|"CONFIGURE_TOTP"|"webauthn-register"|"VERIFY_EMAIL") {
    if(busy)return;setBusy(true);setError("");
    try {await signIn("keycloak",{callbackUrl:"/dashboard/account"},{kc_action:action,max_age:"0"});}
    catch {setError("Halaman SSO belum dapat dibuka. Coba lagi.");setBusy(false);}
  }
  return <div className="space-y-3"><p className="admin-page-copy">Perubahan dilakukan pada formulir SSO Teman Belajar. Anda akan diminta memverifikasi akun dan kembali ke halaman ini. Kata sandi tidak disimpan oleh Portal atau Admin.</p><div className="flex flex-wrap gap-3"><button type="button" className="admin-button" disabled={busy} onClick={()=>void open("UPDATE_PROFILE")}>Ubah Profil Saya</button><button type="button" className="admin-button-secondary" disabled={busy} onClick={()=>void open("UPDATE_PASSWORD")}>Ubah Kata Sandi Saya</button><button type="button" className="admin-button-secondary" disabled={busy||!features?.otp} onClick={()=>void open("CONFIGURE_TOTP")}>Aktifkan OTP / MFA</button><button type="button" className="admin-button-secondary" disabled={busy||!features?.passkey} onClick={()=>void open("webauthn-register")}>Daftarkan Passkey</button><button type="button" className="admin-button-secondary" disabled={busy||!features?.email} onClick={()=>void open("VERIFY_EMAIL")}>Verifikasi Email</button><a href={consoleUrl} target="_blank" rel="noopener noreferrer" className="admin-button-secondary">Keamanan & Sesi SSO</a></div>{!features?.email&&<p role="status">Verifikasi email dan lupa sandi memerlukan SMTP yang belum dikonfigurasi.</p>}<p>Passkey digunakan sebagai faktor kedua pada SSO. Jangan bagikan kode OTP atau kode pemulihan.</p>{busy&&<p role="status">Membuka verifikasi SSO…</p>}{error&&<p role="alert">{error}</p>}</div>;
}
