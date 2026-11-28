import { requireAccountAdministrator, isAccountAdministrator, withAccountRequest } from "@/lib/account-management";
import { NextRequest, NextResponse } from "next/server";
import { kcAdminFetch } from "@/lib/keycloak-admin";

export async function GET(req: NextRequest) {
  return withAccountRequest(req, async () => {
  const session = await requireAccountAdministrator();
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden: Portal Administrator only" }, { status: 403 });
  }

    const res = await kcAdminFetch('/users?max=100');
    if (!res.ok) {
      return NextResponse.json({ error: `Keycloak fetch failed with status ${res.status}` }, { status: res.status });
    }
    const data = await res.json();
    return NextResponse.json(data);
  });
}
