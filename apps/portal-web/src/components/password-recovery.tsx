"use client";
import {signIn} from "next-auth/react";
export function PasswordRecovery({available}:{available:boolean}){
 return <div className="space-y-4"><p className="portal-copy">Pemulihan dilakukan oleh layanan SSO. Buka formulir masuk, pilih “Lupa kata sandi?”, lalu ikuti tautan yang dikirim ke email terdaftar.</p><button type="button" className="portal-button-primary" disabled={!available} onClick={()=>void signIn("keycloak",{callbackUrl:"/profile?tab=account"},{prompt:"login"})}>Buka Pemulihan di SSO</button>{!available&&<p role="status">Pemulihan melalui email belum tersedia. Hubungi Administrator untuk bantuan akses.</p>}</div>;
}
