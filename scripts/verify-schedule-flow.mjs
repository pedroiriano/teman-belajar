import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import {createRequire} from "node:module";
const root=path.resolve(import.meta.dirname,"..");
const require=createRequire(path.join(root,"apps/admin-web/package.json"));
const ts=require("typescript"),React=require("react"),{renderToStaticMarkup}=require("react-dom/server");
const cache=new Map();
function load(file){
  file=file.replaceAll("\\","/");
  if(cache.has(file))return cache.get(file).exports;
  const module={exports:{}};cache.set(file,module);
  const output=ts.transpileModule(fs.readFileSync(path.join(root,file),"utf8"),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,jsx:ts.JsxEmit.ReactJSX,esModuleInterop:true}}).outputText;
  const resolve=name=>{if(cache.has(name))return cache.get(name).exports;if(!name.startsWith("@/")&&!name.startsWith("."))return require(name);const app=file.startsWith("apps/portal-web")?"portal-web":"admin-web";const base=name.startsWith("@/")?`apps/${app}/src/${name.slice(2)}`:path.join(path.dirname(file),name);const found=[base,`${base}.ts`,`${base}.tsx`].find(value=>fs.existsSync(path.join(root,value)));if(!found)throw Error(name);return load(found);};
  new Function("exports","module","require",output)(module.exports,module,resolve);return module.exports;
}


const {jakartaDate,calendarDates,isPublication,scheduleSource}=load("apps/admin-web/src/lib/schedule-presentation.ts");
const {scheduleEventFromApi}=load("apps/admin-web/src/lib/schedule-model.ts");
assert.equal(jakartaDate(new Date("2026-10-16T18:05:00Z")),"2026-10-17");
for(const month of ["2026-02","2026-08","2026-09","2026-10","2026-11","2026-12","2027-01","2028-02"]){const days=calendarDates(month);assert.equal(days.length%7,0);assert.equal(new Date(days[0]).getUTCDay(),1);assert.equal(new Date(days.at(-1)).getUTCDay(),0);assert.equal(new Set(days).size,days.length);assert.equal(days.filter(day=>day.startsWith(month)).length,new Date(Date.UTC(Number(month.slice(0,4)),Number(month.slice(5)),0)).getUTCDate());}
assert.equal(calendarDates("2026-08").length,42);
const event=scheduleEventFromApi({id:"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",entity_id:"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",entity_type:"news",target_date:"2026-10-17",target_time:"09:30:00",title:"Berita",module:"Berita",status:"scheduled",status_label:"Terjadwal",has_conflict:true,failure_reason:"Perlu perbaikan"});
assert.equal(event.targetDate,"2026-10-17");assert.equal(event.targetTime,"09:30");assert.equal(event.statusLabel,"Terjadwal");assert.equal(event.hasConflict,true);assert.equal(event.failureReason,"Perlu perbaikan");assert.equal(isPublication(event),true);assert.equal(isPublication({...event,id:"cohort-"+event.id}),false);assert.equal(isPublication({...event,entityId:"auto-1"}),false);assert.match(scheduleSource({...event,id:"cohort-"+event.id}),/bukan status kelulusan/);assert.throws(()=>scheduleEventFromApi({}));
const component=fs.readFileSync(path.join(root,"apps/admin-web/src/components/schedule/cuba-schedule-calendar.tsx"),"utf8");assert.doesNotMatch(component,/2026-09-01|Selasa, 09.00/);assert.match(component,/router.replace/);assert.match(component,/isPublication\(item\)/);assert.match(component,/scheduleSource\(item\)/);
console.log("PASS: WIB midnight; complete 28-42 day calendars/year/leap transitions; actual API snake-case mapping; publication/native/internal distinctions; dynamic month navigation");

cache.set("next-auth/next",{exports:{getServerSession:async()=>({user:{name:"QA"}})}});
cache.set("next/cache",{exports:{revalidatePath:()=>{}}});
cache.set("apps/admin-web/src/lib/auth.ts",{exports:{authOptions:{}}});
cache.set("apps/admin-web/src/lib/server-auth.ts",{exports:{getServerAccessToken:async()=>"fixture-not-a-real-token"}});
const raw={id:event.id,entity_id:event.entityId,entity_type:"news",title:"Fixture",module:"Berita",status:"scheduled",status_label:"Terjadwal",target_date:"2030-01-02",target_time:"09:30"};
const fetchBefore=globalThis.fetch;let requested;
globalThis.fetch=async(url,opts)=>{requested={url,opts};return Response.json({data:[raw],conflict_count:0});};
const actions=load("apps/admin-web/src/app/actions/schedule.ts");let result=await actions.getScheduleEventsAction("2030-01");assert.equal(result.success,true);assert.equal(result.data[0].targetDate,"2030-01-02");assert.match(requested.url,/month=2030-01/);assert.equal(requested.opts.cache,"no-store");
globalThis.fetch=async()=>new Response(null,{status:503});result=await actions.getScheduleEventsAction("2030-01");assert.equal(result.success,false);
globalThis.fetch=async()=>Response.json(raw);result=await actions.createScheduleEventAction({title:"Fixture",module:"Berita",targetDate:"2030-01-02",targetTime:"09:30",entityId:event.entityId,entityType:"news",owner:""});assert.equal(result.success,true);assert.equal(result.data.entityId,event.entityId);
result=await actions.createScheduleEventAction({title:"Fixture",module:"Berita",targetDate:"2000-01-01",targetTime:"09:30",owner:""});assert.equal(result.success,false);
globalThis.fetch=fetchBefore;console.log("PASS: actual Schedule server-action request/response mapping, API errors and past-date rejection (mocked)");
