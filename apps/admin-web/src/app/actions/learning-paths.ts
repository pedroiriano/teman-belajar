"use server";

import { revalidatePath } from "next/cache";
import { getServerSession } from "next-auth/next";

import { authOptions } from "@/lib/auth";
import { getServerAccessToken } from "@/lib/server-auth";

const API_BASE=process.env.PORTAL_API_INTERNAL_URL;
export type LearningPathKind="course"|"knowledge"|"microlearning"|"webinar";
export type LearningPathStatus="draft"|"in_review"|"approved"|"published"|"archived";
export type LearningPathItemInput={key:string;kind:LearningPathKind;source_ref:string;label:string;summary:string;required:boolean;milestone:boolean;prerequisite_keys:string[]};
export type LearningPathInput={slug:string;title:string;summary:string;description:string;items:LearningPathItemInput[];expected_row_version?:number};
export type LearningPathItem=LearningPathItemInput&{id:string;url?:string;source_state:"available"|"degraded"|"unavailable";source_checked_at:string;sort_order:number};
export type LearningPath={id:string;slug:string;row_version:number;published_version_number?:number;version:{id:string;number:number;title:string;summary:string;description:string;status:LearningPathStatus;items:LearningPathItem[];published_at?:string}};
export type LearningPathOption={kind:LearningPathKind;source_ref:string;label:string;summary?:string;state:"available"|"degraded"|"unavailable"};

async function identity(){const[session,token]=await Promise.all([getServerSession(authOptions),getServerAccessToken()]);return{session:session as typeof session&{roles?:string[]},token}}
async function detail(response:Response,fallback:string){const payload=await response.json().catch(()=>null);return payload?.detail||fallback}
export async function getLearningPathWorkspaceAction(filter:{q?:string;status?:string;page?:number;pageSize?:number}={}) {
  const {session,token}=await identity();
  if(!session||!token||!API_BASE)return{success:false as const,error:"Workspace Jalur Belajar belum tersedia",paths:[],roles:[]};
  const query=new URLSearchParams({q:(filter.q||"").slice(0,100),status:filter.status||"all",page:String(Math.max(1,filter.page||1)),page_size:String([10,20,50].includes(filter.pageSize??10)?filter.pageSize??10:10)});
  try {
    const response=await fetch(`${API_BASE}/api/v1/admin/learning-paths?${query}`,{headers:{Authorization:`Bearer ${token}`},cache:"no-store",signal:AbortSignal.timeout(8000)});
    if(!response.ok)return{success:false as const,error:await detail(response,"Workspace Jalur Belajar belum dapat dimuat"),paths:[],roles:session.roles||[]};
    const paths=await response.json();
    return{success:true as const,pagination:paths.pagination as {page:number;page_size:number;total:number;total_pages:number},paths:(paths.data||[]) as LearningPath[],roles:session.roles||[]};
  }catch{return{success:false as const,error:"Workspace Jalur Belajar belum dapat dijangkau",paths:[],roles:session.roles||[]}}
}
export async function getLearningPathOptionsAction(filter:{kind:string;q:string;page:number}) {
  const {session,token}=await identity();
  if(!session||!token||!API_BASE)return{success:false as const,error:"Sesi atau layanan sumber belum tersedia"};
  const query=new URLSearchParams({kind:filter.kind,q:filter.q,page:String(filter.page),page_size:"20"});
  try {
    const response=await fetch(`${API_BASE}/api/v1/admin/learning-paths/options?${query}`,{headers:{Authorization:`Bearer ${token}`},cache:"no-store",signal:AbortSignal.timeout(8000)});
    if(!response.ok)return{success:false as const,error:await detail(response,"Sumber belum dapat dimuat")};
    const payload=await response.json();
    return{success:true as const,data:(payload.data||[]) as LearningPathOption[],pagination:payload.pagination as {total:number;total_pages:number},provenance:payload.provenance as Record<string,string>};
  }catch{return{success:false as const,error:"Layanan sumber belum dapat dijangkau. Coba lagi."}}
}
async function mutate(path:string,method:string,body:unknown){const{session,token}=await identity();if(!session||!token||!API_BASE)return{success:false as const,error:"Sesi tidak sah"};try{const response=await fetch(`${API_BASE}${path}`,{method,headers:{Authorization:`Bearer ${token}`,"Content-Type":"application/json"},body:JSON.stringify(body),cache:"no-store",signal:AbortSignal.timeout(8000)});if(!response.ok)return{success:false as const,error:await detail(response,"Jalur belum dapat disimpan"),conflict:response.status===409};const data=await response.json() as LearningPath;revalidatePath("/dashboard/learning-paths");revalidatePath("/learning-paths");revalidatePath(`/learning-paths/${data.slug}`);return{success:true as const,data}}catch{return{success:false as const,error:"Layanan Jalur Belajar belum dapat dijangkau"}}}
export async function getLearningPathDetailAction(id:string){const{token}=await identity();if(!token||!API_BASE)return{success:false as const,error:"Sesi tidak sah"};try{const response=await fetch(`${API_BASE}/api/v1/admin/learning-paths/${encodeURIComponent(id)}`,{headers:{Authorization:`Bearer ${token}`},cache:"no-store",signal:AbortSignal.timeout(8000)});if(!response.ok)return{success:false as const,error:await detail(response,"Rincian sumber belum dapat dimuat")};return{success:true as const,data:await response.json() as LearningPath}}catch{return{success:false as const,error:"Rincian sumber belum dapat dijangkau"}}}
export async function createLearningPathAction(input:LearningPathInput){return mutate("/api/v1/admin/learning-paths","POST",input)}
export async function updateLearningPathAction(id:string,input:LearningPathInput){return mutate(`/api/v1/admin/learning-paths/${id}`,"PATCH",input)}
export async function transitionLearningPathAction(id:string,status:LearningPathStatus){return mutate(`/api/v1/admin/learning-paths/${id}/transition`,"POST",{status})}
export async function createLearningPathRevisionAction(id:string,expected:number){return mutate(`/api/v1/admin/learning-paths/${id}/revisions`,"POST",{expected_row_version:expected})}
