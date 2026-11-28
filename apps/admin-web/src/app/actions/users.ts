"use server";
import { requireAccountAdministrator, accountUserId, isAccountAdministrator } from "@/lib/account-management";
import { accountSecurityRequest } from "@/lib/account-security-api";
import { kcAdminFetch } from "@/lib/keycloak-admin";
import { redirect } from "next/navigation";
import { isProductRole, KeycloakRole, ProductRole } from "@/types/user";
import { revalidatePath } from "next/cache";


async function checkAdmin(action: "create" | "edit" = "edit") {return requireAccountAdministrator(action);}

function safeAudit(action: string, actor: string, target: string, details: Record<string, unknown> = {}) {
  console.log(JSON.stringify({
    audit: true,
    action,
    actor,
    target,
    timestamp: new Date().toISOString(),
    outcome: "success",
    ...details
  }));
}

function requiredString(formData: FormData, key: string, maxLength: number): string {
  const value = formData.get(key);
  if (typeof value !== "string") throw new Error(`Invalid ${key}.`);
  const normalized = value.trim();
  if (!normalized || normalized.length > maxLength) throw new Error(`Invalid ${key}.`);
  return normalized;
}

function requestedRoles(formData: FormData): ProductRole[] {
  return formData.getAll("roles").map((value) => {
    if (typeof value !== "string" || !isProductRole(value)) {
      throw new Error("Invalid role assignment attempted.");
    }
    return value;
  }).filter((value,index,array)=>array.indexOf(value)===index);
}

function validatedUserId(userId: string) {return accountUserId(userId);}

export async function createUserAction(formData: FormData) {
  const session = await checkAdmin("create");
  const actor = session.actorId || "unknown";

  const username = requiredString(formData, "username", 255);
  const email = requiredString(formData, "email", 320);
  const firstName = requiredString(formData, "firstName", 255);
  const lastName = requiredString(formData, "lastName", 255);
  const password = formData.get("password");
  if (typeof password !== "string" || password.length > 1024) throw new Error("Kata sandi sementara tidak valid.");
  const roleNames = requestedRoles(formData);
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) throw new Error("Invalid email.");
  if (!/^[A-Za-z0-9._@-]+$/.test(username)) throw new Error("Invalid username.");
  if (password.length < 8) throw new Error("Temporary password must contain at least 8 characters.");
  
  const createRes = await kcAdminFetch("/users", {
    method: "POST",
    body: JSON.stringify({
      username, email, firstName, lastName,
      enabled: true, emailVerified: false,
      credentials: [{ type: "password", value: password, temporary: true }],
    }),
  });
  
  if (!createRes.ok) {
    throw new Error(`Failed to create user. Status: ${createRes.status}`);
  }
  
  const location = createRes.headers.get("Location") || "";
  const userId = location.split("/").pop() || "unknown";
  
  safeAudit("user.created", actor, userId);
  
  if (userId && userId !== "unknown" && roleNames.length > 0) {
    const availableRolesRes = await kcAdminFetch(`/users/${userId}/role-mappings/realm/available`);
    if (!availableRolesRes.ok) throw new Error("Failed to load assignable product roles.");
    const availableRoles = (await availableRolesRes.json()) as KeycloakRole[];
    const rolesToAssign = availableRoles.filter((role) => isProductRole(role.name) && roleNames.includes(role.name));
    if (rolesToAssign.length !== roleNames.length) {
      throw new Error("One or more requested product roles are unavailable.");
    }
    if (rolesToAssign.length > 0) {
      const assignRes = await kcAdminFetch(`/users/${userId}/role-mappings/realm`, {
        method: "POST",
        body: JSON.stringify(rolesToAssign),
      });
      if (!assignRes.ok) throw new Error("Failed to assign product roles.");
      safeAudit("role.assigned", actor, userId, { roles: roleNames });
    }
  }
  
  redirect("/dashboard/users");
}

export async function toggleUserAction(userId: string, enabled: boolean) {
  const session = await checkAdmin();
  const actor = session.actorId || "unknown";
  userId=validatedUserId(userId);
  if (typeof enabled !== "boolean") throw new Error("Status akun tidak valid.");
  if (!enabled && session.actorId?.toLowerCase()===userId) throw new Error("Anda tidak dapat menonaktifkan akun yang sedang digunakan.");
  await accountSecurityRequest(userId,{action:enabled?"enable":"offboard"});

  safeAudit(enabled ? "user.enabled" : "user.disabled", actor, userId);
  revalidatePath(`/dashboard/users/${userId}`);
  revalidatePath("/dashboard/users");
}

export async function updateUserProfileAction(userId: string, formData: FormData) {
  const session = await checkAdmin();
  const actor = session.actorId || "unknown";
  userId=validatedUserId(userId);

  const firstName = requiredString(formData, "firstName", 255);
  const lastName = requiredString(formData, "lastName", 255);
  const email = requiredString(formData, "email", 320);
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) throw new Error("Invalid email.");

  const currentResponse=await kcAdminFetch(`/users/${userId}`);if(!currentResponse.ok)throw new Error("Profil akun belum dapat dimuat.");const currentUser=await currentResponse.json();
  const res = await kcAdminFetch(`/users/${userId}`, {
    method: "PUT",
    body: JSON.stringify({ firstName, lastName, email, ...(email.toLowerCase()!==currentUser.email?.toLowerCase()?{emailVerified:false}:{}) }),
  });
  if (!res.ok) throw new Error(`Failed to update user profile. Status: ${res.status}`);

  safeAudit("user.profile_updated", actor, userId, { fields: ["firstName", "lastName", "email"] });
  revalidatePath(`/dashboard/users/${userId}`);
  revalidatePath("/dashboard/users");
}

export async function updateUserRolesAction(userId: string, formData: FormData) {
  const session = await checkAdmin();
  const actor = session.actorId || "unknown";
  userId=validatedUserId(userId);

  const selectedRoleNames = requestedRoles(formData);
  if(session.actorId?.toLowerCase()===userId.toLowerCase()&&!isAccountAdministrator(selectedRoleNames))throw new Error("Hak Administrator akun sendiri tidak boleh dihapus.");
  
  await accountSecurityRequest(userId,{action:"set_roles",roles:selectedRoleNames});

  revalidatePath(`/dashboard/users/${userId}`);
  revalidatePath("/dashboard/users");
}

export async function requirePasswordChangeAction(userId:string){
 const session=await checkAdmin();userId=validatedUserId(userId);
 const current=await kcAdminFetch(`/users/${userId}`);if(!current.ok)throw new Error("Akun belum dapat dimuat.");
 const user=await current.json();const requiredActions=Array.from(new Set<string>([...(Array.isArray(user.requiredActions)?user.requiredActions:[]),"UPDATE_PASSWORD"]));
 const result=await kcAdminFetch(`/users/${userId}`,{method:"PUT",body:JSON.stringify({requiredActions})});
 if(!result.ok)throw new Error("Permintaan perubahan kata sandi belum dapat disimpan.");
 safeAudit("user.password_change_required",session.actorId||"unknown",userId);
 revalidatePath(`/dashboard/users/${userId}`);
}
