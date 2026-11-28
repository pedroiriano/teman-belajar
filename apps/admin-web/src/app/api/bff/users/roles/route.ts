import { requireAccountAdministrator, isAccountAdministrator, withAccountRequest } from "@/lib/account-management";
import { NextResponse } from "next/server";
import { PRODUCT_ROLES } from "@/types/user";

export async function GET(req: Request) {
  return withAccountRequest(req, async () => {
  const session = await requireAccountAdministrator();
  if (!isAccountAdministrator(session.roles)) {
    return NextResponse.json({ error: "Forbidden" }, { status: 403 });
  }

  return NextResponse.json(PRODUCT_ROLES.map((name) => ({ id: name, name })));
  });
}
