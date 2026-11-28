"use server";

import { getServerSession } from "next-auth/next";
import { authOptions } from "@/lib/auth";
import { getServerAccessToken } from "@/lib/server-auth";
import type { ContentChangePage, ContentChangeRequest, ContentChangeEvent } from "@/lib/content-change-types";

async function request<T>(suffix: string, body?: unknown): Promise<{ success: true; data: T } | { success: false; error: string }> {
  const session = await getServerSession(authOptions);
  const token = await getServerAccessToken();
  if (!session || !token) return { success: false, error: "Sesi tidak sah. Masuk ulang untuk melanjutkan." };
  try {
    const response = await fetch(`${process.env.PORTAL_API_INTERNAL_URL || "http://api:8080"}/api/v1/admin/content-change-requests${suffix}`, {
      method: body ? "POST" : "GET", headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
      body: body ? JSON.stringify(body) : undefined, cache: "no-store", signal: AbortSignal.timeout(10000),
    });
    const data = await response.json().catch(() => null);
    if (!response.ok) return { success: false, error: data?.detail || "Permintaan belum dapat diproses." };
    return { success: true, data: data as T };
  } catch { return { success: false, error: "Layanan permintaan perubahan belum dapat dihubungi. Coba lagi." }; }
}
export async function listContentChangesAction(filter: { entity_type?: string; entity_id?: string; status?: string; page: number; page_size: number }) {
  return request<ContentChangePage>(`?${new URLSearchParams(Object.entries(filter).map(([key,value]) => [key,String(value)]))}`);
}
export async function contentChangeTargetsAction(entityType: string, q: string, page: number) {
  return request<{ data: Array<{id: string; title: string}> }>(`/targets?${new URLSearchParams({entity_type:entityType,q,page:String(page)})}`);
}
export async function createContentChangeAction(input: {entity_type: string; entity_id: string; requested_fields: string; proposed_change: string; reason: string}) { return request<ContentChangeRequest>("",input); }
export async function contentChangeDetailAction(id: string) { return request<{request:ContentChangeRequest;events:ContentChangeEvent[]}>(`/${encodeURIComponent(id)}`); }
export async function decideContentChangeAction(id: string, input: {action:string;note:string;expected_version:number}) { return request<ContentChangeRequest>(`/${encodeURIComponent(id)}/decision`,input); }
