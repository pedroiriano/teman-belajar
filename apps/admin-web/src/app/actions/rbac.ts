"use server";
import { requireAccountAdministrator } from "@/lib/account-management";
import { getServerAccessToken } from "@/lib/server-auth";
import { PermissionAction, RolePolicy } from "@/types/rbac";
import { revalidatePath } from "next/cache";
const API_BASE=process.env.PORTAL_API_INTERNAL_URL||"http://api:8080";
async function request(suffix:string,method="GET",body?:unknown){
 await requireAccountAdministrator(null);
 const token=await getServerAccessToken();if(!token)throw new Error("Sesi berakhir. Masuk ulang untuk melanjutkan.");
 const response=await fetch(`${API_BASE}/api/v1/admin/rbac/roles${suffix}`,{method,headers:{Authorization:`Bearer ${token}`,"Content-Type":"application/json"},body:body?JSON.stringify(body):undefined,cache:"no-store",signal:AbortSignal.timeout(10000)});
 const data=await response.json().catch(()=>null);
 if(!response.ok)throw new Error(data?.detail||"Kebijakan belum dapat disimpan atau dimuat. Coba lagi.");
 return data;
}
function roleDTO(data: {id:string;name:string;description:string;is_system:boolean;permissions:Record<string,PermissionAction[]>;updated_at:string}):RolePolicy{return {id:data.id,name:data.name,description:data.description,isSystem:data.is_system,userCount:0,permissions:data.permissions||{},updatedAt:data.updated_at};}
export async function getRolePoliciesAction():Promise<RolePolicy[]>{const data=await request("");if(!Array.isArray(data))throw new Error("Respons kebijakan tidak valid.");return data.map(roleDTO);}
export async function updateRolePolicyAction(roleId:string,permissions:Record<string,PermissionAction[]>,description?:string):Promise<{success:boolean;role?:RolePolicy;error?:string}>{try{const data=await request(`/${encodeURIComponent(roleId)}`,"PUT",{permissions,description});revalidatePath("/dashboard/roles");return {success:true,role:roleDTO(data)};}catch(error){return {success:false,error:error instanceof Error?error.message:"Perubahan belum disimpan."};}}
export async function createCustomRoleAction(name:string,description:string,templateRoleId?:string):Promise<{success:boolean;role?:RolePolicy;error?:string}>{try{const data=await request("","POST",{name,description,template_id:templateRoleId});revalidatePath("/dashboard/roles");return{success:true,role:roleDTO(data)};}catch(error){return{success:false,error:error instanceof Error?error.message:"Template belum dibuat."};}}
export async function deleteCustomRoleAction(roleId:string):Promise<{success:boolean;error?:string}>{try{await request(`/${encodeURIComponent(roleId)}`,"DELETE");revalidatePath("/dashboard/roles");return{success:true};}catch(error){return{success:false,error:error instanceof Error?error.message:"Template belum dihapus."};}}
