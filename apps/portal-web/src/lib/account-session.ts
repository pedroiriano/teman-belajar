import type { JWT } from "next-auth/jwt";
export async function validateAccountSession(token: JWT): Promise<JWT> {
  if (typeof token.accessToken !== "string") return token;
  if (typeof token.accountCheckedAt === "number" && Date.now() - token.accountCheckedAt < 15000) return token;
  try {
    const response = await fetch(`${process.env.PORTAL_API_INTERNAL_URL || "http://api:8080"}/api/v1/account/session`, {
      headers: {Authorization:`Bearer ${token.accessToken}`}, cache:"no-store", signal:AbortSignal.timeout(5000),
    });
    if (response.status === 401) return {...token, accessToken:undefined,refreshToken:undefined,roles:[],error:"SessionRevoked",tokenError:"SessionRevoked"};
    if (!response.ok) return {...token,error:"AccountSecurityUnavailable",tokenError:"AccountSecurityUnavailable"};
    return {...token,accountCheckedAt:Date.now(),error:undefined,tokenError:undefined};
  } catch {return {...token,error:"AccountSecurityUnavailable",tokenError:"AccountSecurityUnavailable"};}
}
