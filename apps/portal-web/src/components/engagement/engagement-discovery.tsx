"use client";

import { PagedCards } from "@/components/techwind/paged-cards";
import Link from "next/link";
import { useEffect, useState } from "react";
import { PortalIcon } from "@/components/portal-icon";
import { allowedLearningPathUrl } from "@/lib/learning-path-url";
import type { EngagementItem, EngagementList, Recommendation, RecommendationList } from "@/lib/engagement/types";

type SectionState = {items:EngagementItem[]; loading:boolean; error:boolean};
const empty:SectionState = {items:[],loading:true,error:false};
const reasonLabels: Record<Recommendation["reason"], string> = {
  same_category:"Topik serupa dengan konten tersimpan",recent_interest:"Selaras dengan konten yang baru dilihat",popular_rating:"Selaras dengan materi yang Anda nilai tinggi",fallback_recent:"Konten publik terbaru",editorial_pin:"Pilihan Kurasi Editorial",
};
const itemKey = (item:EngagementItem) => `${item.target_type}-${item.target_id}`;

function ContentCard({item,reason,onRemove,pending}:{item:EngagementItem;reason?:string;onRemove?:(item:EngagementItem)=>void;pending:boolean}) {
  const available=allowedLearningPathUrl(item.url);
  return <article className="portal-card flex h-full min-w-0 flex-col p-5">
    <div className="flex flex-wrap items-start justify-between gap-2"><span className="portal-badge">{item.target_type==="microlearning"?"Pembelajaran Singkat":"Pusat Pengetahuan"}</span>{onRemove&&<button type="button" disabled={pending} onClick={()=>onRemove(item)} className="text-xs font-bold text-rose-700 dark:text-rose-300 disabled:opacity-50" aria-label={`Hapus bookmark ${item.title}`}>Hapus bookmark</button>}</div>
    <h3 className="mt-4 break-words text-lg font-black leading-6 text-slate-900 dark:text-white">{available?<Link href={item.url} className="hover:text-teal-700 dark:hover:text-teal-400">{item.title}</Link>:item.title}</h3>
    {item.summary&&<p className="portal-copy mt-3 line-clamp-3 text-sm leading-6">{item.summary}</p>}
    {reason&&<p className="mt-4 flex items-start gap-2 text-xs font-semibold text-teal-700 dark:text-teal-300"><PortalIcon name="sparkles" className="mt-0.5 h-4 w-4 shrink-0"/>{reason}</p>}
    {available?<Link href={item.url} className="mt-auto pt-5 text-sm font-bold text-teal-700 hover:underline dark:text-teal-300">Pelajari sekarang →</Link>:<p className="portal-copy mt-auto pt-5 text-sm">Materi belum tersedia.</p>}
  </article>;
}

function Section({id,title,state,emptyMessage,reasons,onRetry,onRemove,pending}:{id:string;title:string;state:SectionState;emptyMessage:string;reasons?:Map<string,string>;onRetry:()=>void;onRemove?:(item:EngagementItem)=>void;pending:boolean}) {
  return <section id={id} className="mt-12 scroll-mt-28" aria-labelledby={`${id}-title`} aria-busy={state.loading}>
    <h2 id={`${id}-title`} className="text-2xl font-black text-slate-900 dark:text-white">{title}</h2>
    {state.loading?<p role="status" className="portal-copy mt-4">Memuat {title.toLowerCase()}…</p>:state.error?<div role="alert" className="portal-card mt-4 p-5"><p className="portal-copy">{title} belum dapat dimuat. Data Anda tidak dihapus.</p><button type="button" onClick={onRetry} className="portal-button-secondary mt-3">Coba Lagi</button></div>:state.items.length?<PagedCards label={title} className="mt-5 grid gap-5 md:grid-cols-2 xl:grid-cols-3">{state.items.map(item=><ContentCard key={itemKey(item)} item={item} reason={reasons?.get(itemKey(item))} onRemove={onRemove} pending={pending}/>)}</PagedCards>:<div className="portal-card mt-4 p-5"><p role="status" className="portal-copy">{emptyMessage}</p><div className="mt-4 flex flex-wrap gap-3"><Link href="/microlearning" className="portal-button-secondary text-sm">Pembelajaran Singkat</Link><Link href="/knowledge" className="portal-button-secondary text-sm">Pusat Pengetahuan</Link></div></div>}
  </section>;
}

export function EngagementDiscovery() {
  const [bookmarks,setBookmarks]=useState<SectionState>(empty);
  const [recent,setRecent]=useState<SectionState>(empty);
  const [recommendations,setRecommendations]=useState<SectionState>(empty);
  const [reasons,setReasons]=useState<Map<string,string>>(new Map());
  const [personalized,setPersonalized]=useState(false);
  const [revision,setRevision]=useState(0);
  const [pending,setPending]=useState(false);
  const [message,setMessage]=useState("");
  useEffect(()=>{
    const controller=new AbortController();
    async function read(path:string,setState:(state:SectionState)=>void,recommendation=false){
      try {
        const response=await fetch(`/api/engagement/${path}`,{cache:"no-store",signal:AbortSignal.any([controller.signal,AbortSignal.timeout(8000)])});
        if(!response.ok)throw Error("unavailable");
        const payload=await response.json() as EngagementList & Partial<RecommendationList>;
        if(!Array.isArray(payload.data))throw Error("invalid response");
        if(controller.signal.aborted)return;
        setState({items:payload.data,loading:false,error:false});
        if(recommendation){setPersonalized(!!payload.personalized);setReasons(new Map((payload.data as Recommendation[]).map(item=>[itemKey(item),reasonLabels[item.reason]])));}
      }catch{if(!controller.signal.aborted)setState({items:[],loading:false,error:true});}
    }
    void read("bookmarks",setBookmarks);void read("recent-views",setRecent);void read("recommendations",setRecommendations,true);
    const refresh=()=>{if(document.visibilityState==="visible")setRevision(value=>value+1);};
    window.addEventListener("focus",refresh);
    return()=>{controller.abort();window.removeEventListener("focus",refresh);};
  },[revision]);
  function retry(){setBookmarks(state=>({...state,loading:true}));setRecent(state=>({...state,loading:true}));setRecommendations(state=>({...state,loading:true}));setRevision(value=>value+1);}
  async function remove(item:EngagementItem){
    if(pending)return;setPending(true);setMessage("");
    try{const response=await fetch(`/api/engagement/bookmarks/${encodeURIComponent(item.target_type)}/${encodeURIComponent(item.target_id)}`,{method:"DELETE",signal:AbortSignal.timeout(8000)});if(!response.ok)throw Error();setBookmarks(state=>({...state,items:state.items.filter(value=>itemKey(value)!==itemKey(item))}));setMessage("Bookmark dihapus. Anda dapat menyimpannya lagi dari halaman materi.");setRevision(value=>value+1);}catch{setMessage("Bookmark belum dapat dihapus. Coba lagi.");}finally{setPending(false);}
  }
  return <div>{message&&<p role="status" className="portal-copy mt-6">{message}</p>}
    <Section id="engagement-koleksi-anda" title="Konten Tersimpan" state={bookmarks} emptyMessage="Belum ada bookmark. Simpan materi melalui tombol Bookmark pada halaman materi." onRetry={retry} onRemove={item=>void remove(item)} pending={pending}/>
    <Section id="engagement-aktivitas-terbaru" title="Riwayat Baca Pusat Pengetahuan" state={recent} emptyMessage="Belum ada riwayat baca Pusat Pengetahuan. Progres Pembelajaran Singkat tersimpan pada halaman materinya." onRetry={retry} pending={pending}/>
    <Section id="engagement-temukan-berikutnya" title={personalized?"Rekomendasi untuk Anda":"Mungkin Menarik untuk Anda"} state={recommendations} emptyMessage="Belum ada rekomendasi yang tersedia." reasons={reasons} onRetry={retry} pending={pending}/>
  </div>;
}
