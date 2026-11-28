import "server-only";
import { getServerAccessToken } from "@/lib/server-auth";
export type SecurityFeatures={otp:boolean;passkey:boolean;email:boolean;reset_password:boolean};
export type AccessLease={id:string;role:string;expires_at:string;state:string};
export type AccountSecurityState={user:{enabled:boolean;email_verified:boolean;required_actions:string[];roles:string[]};credentials:{type:string;label:string}[];leases:AccessLease[];revocation_pending:boolean;features:SecurityFeatures};
export async function accountSecurityRequest(id:string,body?:unknown):Promise<AccountSecurityState>{
  const token=await getServerAccessToken();if(!token)throw Error("Sesi berakhir. Masuk ulang.");
  const response=await fetch(`${process.env.PORTAL_API_INTERNAL_URL || "http://api:8080"}/api/v1/admin/accounts/${id}/security`,{method:body?"POST":"GET",headers:{Authorization:`Bearer ${token}`,"Content-Type":"application/json"},body:body?JSON.stringify(body):undefined,cache:"no-store",signal:AbortSignal.timeout(25000)});
  const data=await response.json().catch(()=>null);if(!response.ok)throw Error(data?.detail||"Layanan keamanan akun belum tersedia.");return data;
}
export async function getSecurityFeatures():Promise<SecurityFeatures>{
  try{const response=await fetch(`${process.env.PORTAL_API_INTERNAL_URL||"http://api:8080"}/api/v1/account/security-features`,{cache:"no-store",signal:AbortSignal.timeout(10000)});if(response.ok)return await response.json();}catch{}
  return {otp:false,passkey:false,email:false,reset_password:false};
}
