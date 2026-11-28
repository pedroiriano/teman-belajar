import "server-only";
import { getServerSession } from "next-auth/next";
import { authOptions } from "@/lib/auth";
import { NextResponse } from "next/server";
import { getServerAccessToken } from "@/lib/server-auth";
import { kcAdminFetch } from "@/lib/keycloak-admin";

export class AccountAccessError extends Error {
  constructor(message: string, readonly status: number) { super(message); }
}

export function isAccountAdministrator(roles?: readonly string[]) {
  return !!roles?.some(role => role === "Portal Administrator" || role === "Super Administrator");
}
export function accountUserId(value: string) {
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value)) throw new AccountAccessError("ID akun tidak valid.", 422);
  return value.toLowerCase();
}
export async function requireAccountAdministrator(action: "read" | "create" | "edit" | null = "read") {
  const session = await getServerSession(authOptions);
  if (!session) throw new AccountAccessError("Sesi berakhir. Masuk ulang.", 401);
  if (!isAccountAdministrator(session.roles) || !session.actorId) throw new AccountAccessError("Akses pengelolaan akun ditolak.", 403);
  const actorId = accountUserId(session.actorId);
  const sessionToken=await getServerAccessToken();
  if(!sessionToken)throw new AccountAccessError("Sesi berakhir. Masuk ulang.",401);
  const active=await fetch(`${process.env.PORTAL_API_INTERNAL_URL||"http://api:8080"}/api/v1/account/session`,{headers:{Authorization:`Bearer ${sessionToken}`},cache:"no-store",signal:AbortSignal.timeout(10000)});
  if(!active.ok)throw new AccountAccessError("Sesi telah dicabut atau belum dapat diverifikasi.",active.status===401?401:503);
  const [userResponse, rolesResponse] = await Promise.all([
    kcAdminFetch(`/users/${actorId}`),
    kcAdminFetch(`/users/${actorId}/role-mappings/realm/composite`),
  ]);
  if (!userResponse.ok || !rolesResponse.ok) throw new AccountAccessError("Kewenangan akun belum dapat diverifikasi. Coba lagi.", 503);
  const user = await userResponse.json();
  const roles = await rolesResponse.json();
  if (!user.enabled || !Array.isArray(roles) || !isAccountAdministrator(roles.map(role => role.name))) throw new AccountAccessError("Kewenangan Administrator sudah tidak aktif. Masuk ulang.", 403);
  const liveRoles = roles.map((role: { name: string }) => role.name);
  if (action && !liveRoles.includes("Super Administrator")) {
    const token = await getServerAccessToken();
    if (!token) throw new AccountAccessError("Sesi berakhir. Masuk ulang.", 401);
    const response = await fetch(`${process.env.PORTAL_API_INTERNAL_URL || "http://api:8080"}/api/v1/admin/rbac/roles`, {
      headers: { Authorization: `Bearer ${token}` }, cache: "no-store", signal: AbortSignal.timeout(10000),
    });
    if (!response.ok) throw new AccountAccessError("Kebijakan akun belum dapat diverifikasi.", [401,403].includes(response.status) ? response.status : 503);
    const policies: { is_system: boolean; name: string; permissions?: Record<string, string[]> }[] = await response.json();
    if (!Array.isArray(policies) || !policies.some(policy => policy.is_system && liveRoles.includes(policy.name) && policy.permissions?.users?.includes(action))) {
      throw new AccountAccessError("Kebijakan hak akses tidak mengizinkan tindakan pengelolaan akun ini.", 403);
    }
  }
  return session;
}
export function assertAccountRequestOrigin(request: Request) {
  const expected = new URL(process.env.NEXTAUTH_URL || "http://localhost:3101").origin;
  if (request.headers.get("origin") !== expected) throw new AccountAccessError("Permintaan lintas situs ditolak.", 403);
}

export async function withAccountRequest(request: Request, work: () => Promise<Response>) {
  try {
    if (Number(request.headers.get("content-length") || 0) > 32768) throw new AccountAccessError("Permintaan terlalu besar.", 413);
    const response = await work();
    response.headers.set("Cache-Control", "no-store");
    return response;
  }
  catch (error) {
    const status = error instanceof AccountAccessError ? error.status : error instanceof SyntaxError ? 422 : 503;
    const message = error instanceof AccountAccessError ? error.message : status === 422 ? "Format permintaan tidak valid." : "Layanan akun belum dapat dihubungi. Coba lagi.";
    return NextResponse.json({ error: message }, { status, headers: { "Cache-Control": "no-store" } });
  }
}

export async function readAccountJSON(request: Request): Promise<unknown> {
  if (!request.body) throw new AccountAccessError("Isi permintaan diperlukan.", 422);
  const reader = request.body.getReader(); const chunks: Uint8Array[] = []; let size = 0;
  while (true) {
    const {done,value} = await reader.read(); if (done) break;
    size += value.byteLength;
    if (size > 32768) { await reader.cancel(); throw new AccountAccessError("Permintaan terlalu besar.", 413); }
    chunks.push(value);
  }
  const bytes = new Uint8Array(size); let offset = 0;
  for (const chunk of chunks) { bytes.set(chunk,offset); offset += chunk.byteLength; }
  return JSON.parse(new TextDecoder().decode(bytes));
}

export function auditAccountMutation(action: string, actor: string | undefined, target: string) {
  console.info(JSON.stringify({audit:true,action,actor:actor||"unknown",target,outcome:"success",timestamp:new Date().toISOString()}));
}
