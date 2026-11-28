import {accountSecurityRequest} from "@/lib/account-security-api";
import { requireAccountAdministrator, assertAccountRequestOrigin, accountUserId, isAccountAdministrator, withAccountRequest, readAccountJSON, auditAccountMutation } from "@/lib/account-management";
import { NextRequest, NextResponse } from "next/server";
import { kcAdminFetch } from "@/lib/keycloak-admin";
import { isProductRole, KeycloakRole } from "@/types/user";

function parseProductRoleNames(candidate: unknown): string[] | null {
  if (!Array.isArray(candidate)) return null;
  const roles = new Set<string>();
  for (const value of candidate) {
    if (typeof value !== "object" || value === null) return null;
    const role = value as { id?: unknown; name?: unknown };
    if (typeof role.name !== "string" || !isProductRole(role.name)) return null;
    roles.add(role.name);
  }
  return [...roles];
}

export async function GET(req: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  return withAccountRequest(req, async () => {
  const session = await requireAccountAdministrator();
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  }

  const { id:rawId } = await params;
  const id=accountUserId(rawId);
    const res = await kcAdminFetch(`/users/${id}/role-mappings/realm`);
    if (!res.ok) return NextResponse.json({ error: "Role provider unavailable" }, { status: 502 });
    const roles = (await res.json()) as KeycloakRole[];
    return NextResponse.json(roles.filter((role) => isProductRole(role.name)));
  });
}

export async function POST(req: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  return withAccountRequest(req, async () => {
  assertAccountRequestOrigin(req);
  const session = await requireAccountAdministrator("edit");
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  }

  const { id:rawId } = await params;
  const id=accountUserId(rawId);
    const roleNames = parseProductRoleNames(await readAccountJSON(req));
    if (!roleNames) return NextResponse.json({ error: "Only canonical product roles may be assigned" }, { status: 422 });
    const availableRes = await kcAdminFetch(`/users/${id}/role-mappings/realm/available`);
    if (!availableRes.ok) return NextResponse.json({ error: "Role provider unavailable" }, { status: 502 });
    const availableRoles = (await availableRes.json()) as KeycloakRole[];
    const body = availableRoles.filter((role) => isProductRole(role.name) && roleNames.includes(role.name));
    if (body.length !== roleNames.length) {
      return NextResponse.json({ error: "Requested product role is unavailable" }, { status: 422 });
    }
    const current=await kcAdminFetch(`/users/${id}/role-mappings/realm`);if(!current.ok)throw Error("Peran tidak tersedia");
    const assigned=(await current.json()) as KeycloakRole[];
    await accountSecurityRequest(id,{action:"set_roles",roles:Array.from(new Set([...assigned.filter(role=>isProductRole(role.name)).map(role=>role.name),...roleNames]))});
    auditAccountMutation("role.mapping_updated", session.actorId, id);
    return NextResponse.json({ success: true });
  });
}

export async function DELETE(req: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  return withAccountRequest(req, async () => {
  assertAccountRequestOrigin(req);
  const session = await requireAccountAdministrator("edit");
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  }

  const { id:rawId } = await params;
  const id=accountUserId(rawId);
    const roleNames = parseProductRoleNames(await readAccountJSON(req));
    if (!roleNames) return NextResponse.json({ error: "Only canonical product roles may be removed" }, { status: 422 });
    const currentRes = await kcAdminFetch(`/users/${id}/role-mappings/realm`);
    if (!currentRes.ok) return NextResponse.json({ error: "Role provider unavailable" }, { status: 502 });
    const currentRoles = (await currentRes.json()) as KeycloakRole[];
    if(session.actorId?.toLowerCase()===id&&!isAccountAdministrator(currentRoles.filter(role=>!roleNames.includes(role.name)).map(role=>role.name)))return NextResponse.json({error:"Hak Administrator akun sendiri tidak dapat dihapus"},{status:409});
    const body = currentRoles.filter((role) => isProductRole(role.name) && roleNames.includes(role.name));
    if (body.length !== roleNames.length) {
      return NextResponse.json({ error: "Requested product role is not assigned" }, { status: 422 });
    }
    await accountSecurityRequest(id,{action:"set_roles",roles:currentRoles.filter(role=>isProductRole(role.name)&&!roleNames.includes(role.name)).map(role=>role.name)});
    auditAccountMutation("role.mapping_updated", session.actorId, id);
    return NextResponse.json({ success: true });
  });
}
