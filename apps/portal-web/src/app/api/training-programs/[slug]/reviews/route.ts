import { NextRequest, NextResponse } from "next/server";
import { proxyEngagementRequest } from "@/lib/engagement/proxy";

type Context = { params: Promise<{ slug: string }> };
const headers = { "Cache-Control": "no-store" };
export async function GET(request: NextRequest, { params }: Context) {
  const { slug } = await params;
  const base = process.env.PORTAL_API_INTERNAL_URL;
  if (!base) return NextResponse.json({ error: "Layanan ulasan belum siap" }, { status: 503, headers });
  try {
    const response = await fetch(`${base}/api/v1/training-programs/${encodeURIComponent(slug)}/reviews${new URL(request.url).search}`, { cache: "no-store", signal: AbortSignal.timeout(8000) });
    return NextResponse.json(await response.json(), { status: response.status, headers });
  } catch { return NextResponse.json({ error: "Ulasan belum dapat dimuat" }, { status: 503, headers }); }
}
export async function POST(request: NextRequest, { params }: Context) {
  const { slug } = await params;
  if (Number(request.headers.get("content-length")) > 65536) return NextResponse.json({ error: "Ulasan terlalu panjang" }, { status: 413, headers });
  let body: unknown;
  try { const text = await request.text(); if (new TextEncoder().encode(text).length > 65536) return NextResponse.json({ error: "Ulasan terlalu panjang" }, { status: 413, headers }); body = JSON.parse(text); }
  catch { return NextResponse.json({ error: "Format ulasan tidak valid" }, { status: 422, headers }); }
  return proxyEngagementRequest(request, `/api/v1/training-programs/${encodeURIComponent(slug)}/reviews`, { method: "POST", body: JSON.stringify(body) });
}
export async function DELETE(request: NextRequest, { params }: Context) {
  const { slug } = await params;
  return proxyEngagementRequest(request, `/api/v1/training-programs/${encodeURIComponent(slug)}/reviews/my`, { method: "DELETE" });
}
