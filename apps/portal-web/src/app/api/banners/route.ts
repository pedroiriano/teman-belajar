import { NextResponse } from "next/server";
import { getActiveBanners } from "@/lib/banners";

export const dynamic = "force-dynamic";

export async function GET() {
  const headers = { "Cache-Control": "no-store, max-age=0" };
  try {
    return NextResponse.json({ slides: await getActiveBanners() }, { headers });
  } catch {
    return NextResponse.json({ title: "Banner belum dapat dimuat" }, { status: 503, headers });
  }
}
