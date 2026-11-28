import {accountSecurityRequest} from "@/lib/account-security-api";
import { requireAccountAdministrator, assertAccountRequestOrigin, accountUserId, isAccountAdministrator, withAccountRequest, readAccountJSON, auditAccountMutation } from "@/lib/account-management";
import { NextRequest, NextResponse } from "next/server";
import { kcAdminFetch } from "@/lib/keycloak-admin";

export async function GET(req: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  return withAccountRequest(req, async () => {
  const session = await requireAccountAdministrator();
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  }

  const { id:rawId } = await params;
  const id=accountUserId(rawId);
    const res = await kcAdminFetch(`/users/${id}`);
    if (!res.ok) return NextResponse.json({ error: `Keycloak fetch failed with status ${res.status}` }, { status: res.status });
    return NextResponse.json(await res.json());
  });
}

export async function PATCH(req: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  return withAccountRequest(req, async () => {
  assertAccountRequestOrigin(req);
  const session = await requireAccountAdministrator("edit");
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  }

  const { id:rawId } = await params;
  const id=accountUserId(rawId);
	if (!/^[0-9a-f-]{36}$/i.test(id)) {
	  return NextResponse.json({ error: "Invalid user identifier" }, { status: 422 });
	}
	const candidate: unknown = await readAccountJSON(req);
	if (typeof candidate !== "object" || candidate === null ||
		Object.keys(candidate).some((key) => key !== "enabled") ||
		typeof (candidate as { enabled?: unknown }).enabled !== "boolean") {
	  return NextResponse.json({ error: "Only the enabled Boolean field is accepted" }, { status: 422 });
	}
	const body = { enabled: (candidate as { enabled: boolean }).enabled };
    if(!body.enabled&&session.actorId?.toLowerCase()===id)return NextResponse.json({error:"Akun sendiri tidak dapat dinonaktifkan"},{status:409});
    await accountSecurityRequest(id,{action:body.enabled?"enable":"offboard"});
    auditAccountMutation("user.status_updated", session.actorId, id);
    return NextResponse.json({ success: true });
  });
}
