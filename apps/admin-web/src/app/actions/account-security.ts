"use server";
import {requireAccountAdministrator,accountUserId} from "@/lib/account-management";
import {accountSecurityRequest} from "@/lib/account-security-api";
import {revalidatePath} from "next/cache";
export async function manageAccountSecurity(id:string,body:{action:string;role?:string;expires_at?:string;lease_id?:string}){
  try{await requireAccountAdministrator("edit");id=accountUserId(id);await accountSecurityRequest(id,body);revalidatePath(`/dashboard/users/${id}`);revalidatePath("/dashboard/users");return {success:true};}
  catch(error){return {success:false,error:error instanceof Error?error.message:"Permintaan belum dapat diproses."};}
}
