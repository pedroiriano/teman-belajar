"use client";

import { useState } from "react";
import Link from "next/link";
import type { TranscriptCourseItem } from "@/lib/transcript";

const columns = [
  {key:"short_name",label:"Kode"}, {key:"course_name",label:"Nama Pelatihan / Kursus"},
  {key:"category",label:"Kategori"}, {key:"status",label:"Status"}, {key:"progress",label:"Progres"},
  {key:"completed_at",label:"Selesai formal"}, {key:"certificate_issued_at",label:"Sertifikat terbit"},
  {key:"final_grade",label:"Nilai Akhir (0–100)"}, {key:"certificate_code",label:"Kode Sertifikat"},
] as const;
type SortKey = typeof columns[number]["key"];
export function transcriptStatus(course: TranscriptCourseItem) {
  return course.completed ? "Selesai" : !course.progress_available || !Number.isFinite(course.progress) ? "Progres belum tersedia" : course.progress > 0 ? "Sedang berjalan" : "Belum dimulai";
}
export function transcriptValue(course: TranscriptCourseItem, key: SortKey): string | number {
  if (key === "completed_at" || key === "certificate_issued_at") return course[key] ? new Date(course[key]! * 1000).toLocaleDateString("id-ID",{timeZone:"Asia/Jakarta"}) : "Belum tersedia";
  if (key === "status") return transcriptStatus(course);
  if (key === "progress") return course.progress_available && Number.isFinite(course.progress) ? Math.round(Math.min(100,Math.max(0,course.progress))) : "—";
  if (key === "final_grade" && /^\d+(?:[.,]\d+)?%?$/.test(course.final_grade)) return Number(course.final_grade.replace(",", ".").replace("%", ""));
  return course[key] ?? "";
}
export function transcriptCsv(courses: TranscriptCourseItem[]) {
  const quote = (value: string | number) => {
    const text=String(value); const safe=typeof value === "number" ? text : /^[\s]*[=+\-@]|^[\t\r]/.test(text) ? `'${text}` : text;
    return `"${safe.replaceAll('"','""')}"`;
  };
  return "\uFEFF" + [columns.map(col=>col.label),...courses.map(course=>columns.map(col=>transcriptValue(course,col.key)))].map(row=>row.map(quote).join(",")).join("\r\n");
}
export function TranscriptTable({courses}:{courses:TranscriptCourseItem[]}) {
  const [query,setQuery]=useState(""); const [status,setStatus]=useState("all");
  const [sort,setSort]=useState<SortKey>("course_name"); const [direction,setDirection]=useState<"asc"|"desc">("asc");
  const [size,setSize]=useState(10); const [page,setPage]=useState(1);
  const [selection,setSelection]=useState<{scope:string;ids:Set<number>}>({scope:"",ids:new Set()});
  const filtered=courses.filter(course=>(status==="all"||transcriptStatus(course)===status)&&columns.some(col=>String(transcriptValue(course,col.key)).toLocaleLowerCase("id").includes(query.trim().toLocaleLowerCase("id"))));
  const ordered=[...filtered].sort((a,b)=>{const left=transcriptValue(a,sort),right=transcriptValue(b,sort);return (typeof left==="number"&&typeof right==="number" ? left-right : String(left).localeCompare(String(right),"id",{numeric:true,sensitivity:"base"}))*(direction==="asc"?1:-1);});
  const pages=Math.max(1,Math.ceil(ordered.length/size)); const current=Math.min(page,pages);
  const visible=ordered.slice((current-1)*size,current*size);
  const scope=JSON.stringify([query,status,sort,direction,size,current,visible.map(item=>item.course_id)]);
  const selected=selection.scope===scope ? selection.ids : new Set<number>();
  const all=visible.length>0&&visible.every(item=>selected.has(item.course_id)); const some=visible.some(item=>selected.has(item.course_id));
  function select(ids:number[],checked:boolean) {const next=new Set(selected);ids.forEach(id=>checked?next.add(id):next.delete(id));setSelection({scope,ids:next});}
  function exportSelected() {const url=URL.createObjectURL(new Blob([transcriptCsv(visible.filter(item=>selected.has(item.course_id)))],{type:"text/csv;charset=utf-8"}));const link=document.createElement("a");link.href=url;link.download="teman-belajar-transkrip-terpilih.csv";link.click();window.setTimeout(()=>URL.revokeObjectURL(url),0);}
  return <section className="space-y-4 print:hidden" aria-label="Daftar pelatihan transkrip">
    <div className="flex flex-wrap items-end gap-3">
      <label className="min-w-0 flex-1 text-xs font-bold">Cari pelatihan<input type="search" className="portal-input mt-1 w-full" value={query} onChange={event=>{setQuery(event.target.value);setPage(1);}} placeholder="Nama, kode, kategori, atau sertifikat" /></label>
      <label className="text-xs font-bold">Status<select className="portal-input mt-1 block" value={status} onChange={event=>{setStatus(event.target.value);setPage(1);}}><option value="all">Semua status</option>{[...new Set(courses.map(transcriptStatus))].map(value=><option key={value}>{value}</option>)}</select></label>
    </div>
    {selected.size>0&&<div className="flex flex-wrap items-center gap-3" role="region" aria-label="Pilihan pelatihan"><span>{selected.size} baris dipilih pada halaman ini</span><button type="button" className="portal-button-secondary" onClick={exportSelected}>Ekspor CSV terpilih</button><button type="button" className="portal-button-secondary" onClick={()=>setSelection({scope,ids:new Set()})}>Batal pilih</button></div>}
    <div className="overflow-x-auto rounded-xl border border-[var(--portal-border)]"><table className="w-full border-collapse text-left text-xs">
      <caption className="sr-only">Pelatihan dan riwayat capaian Anda</caption>
      <thead className="bg-[var(--portal-panel-muted)]"><tr>
        <th scope="col" className="p-3"><input type="checkbox" checked={all} disabled={!visible.length} ref={element=>{if(element)element.indeterminate=some&&!all;}} onChange={event=>select(visible.map(item=>item.course_id),event.target.checked)} aria-label="Pilih semua baris di halaman ini" /></th>
        {columns.map(col=><th key={col.key} scope="col" className="whitespace-nowrap p-3" aria-sort={sort===col.key ? direction==="asc"?"ascending":"descending" : "none"}><button type="button" className="inline-flex items-center gap-2 rounded focus-visible:ring-2 focus-visible:ring-teal-500" onClick={()=>{setSort(col.key);setDirection(sort===col.key&&direction==="asc"?"desc":"asc");setPage(1);}} aria-label={`Urutkan berdasarkan ${col.label}`}>{col.label}<span aria-hidden="true">{sort===col.key ? direction==="asc"?"↑":"↓" : "↕"}</span></button></th>)}
      </tr></thead>
      <tbody className="divide-y divide-[var(--portal-border)]">{visible.length ? visible.map(course=><tr key={course.course_id}>
        <td className="p-3"><input type="checkbox" checked={selected.has(course.course_id)} onChange={event=>select([course.course_id],event.target.checked)} aria-label={`Pilih pelatihan ${course.course_name}`} /></td>
        {columns.map(col=><td key={col.key} className="p-3">{col.key==="certificate_code"&&course.certificate_code && course.verification_url ? <Link className="font-bold text-teal-700 dark:text-teal-300 underline" href={course.verification_url!}>{course.certificate_code}</Link> : <span>{transcriptValue(course,col.key)===""?"—":transcriptValue(course,col.key)}{col.key==="progress"&&typeof transcriptValue(course,col.key)==="number"?"%":""}</span>}</td>)}
      </tr>) : <tr><td colSpan={columns.length+1} className="p-6 text-center" role="status">Tidak ada pelatihan yang sesuai pencarian atau status.</td></tr>}</tbody>
    </table></div>
    <nav className="flex flex-wrap items-center justify-between gap-3 text-xs" aria-label="Paginasi transkrip">
      <p role="status">Menampilkan {ordered.length?(current-1)*size+1:0}–{Math.min(current*size,ordered.length)} dari {ordered.length} data</p>
      <label>Data per halaman<select className="portal-input ml-2" value={size} onChange={event=>{setSize(Number(event.target.value));setPage(1);}}>{[10,20,50].map(value=><option key={value}>{value}</option>)}</select></label>
      <div className="flex items-center gap-2"><button type="button" className="portal-button-secondary" disabled={current<=1} onClick={()=>setPage(current-1)}>Sebelumnya</button><span>{current}/{pages}</span><button type="button" className="portal-button-secondary" disabled={current>=pages} onClick={()=>setPage(current+1)}>Berikutnya</button></div>
    </nav>
    <p className="text-xs text-[var(--portal-muted)]">Pilihan baris dan filter hanya memengaruhi tampilan layar. Cetak transkrip tetap memuat seluruh data.</p>
  </section>;
}
