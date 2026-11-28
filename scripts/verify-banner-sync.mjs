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

const {publicBannerSlides}=load("apps/portal-web/src/lib/public-banner-model.ts");
const item={id:"banner-1",is_active:true,title:"Aktif",description:"Deskripsi",image_url:"/api/v1/media/cd8bf0dc-43ea-471d-9889-d2c043b8d980/content",sort_order:2,align:"left"};
assert.equal(publicBannerSlides({data:[item,{...item,id:"off",is_active:false}]}).length,1);
assert.deepEqual(publicBannerSlides({data:[]}),[]);
assert.throws(()=>publicBannerSlides({}));
assert.equal(publicBannerSlides({data:[{...item,image_url:"javascript:alert(1)"}]}).length,0);
assert.equal(publicBannerSlides({data:[{...item,cta_href:"javascript:alert(1)"} ]})[0].ctaHref,"/catalog");
assert.equal(publicBannerSlides({data:[{...item,image_url:"http://api:8080"+item.image_url} ]})[0].image,item.image_url);
assert.deepEqual(publicBannerSlides({data:[item,{...item,id:"first",sort_order:1}]}).map(row=>row.id),["first","banner-1"]);
const originalFetch=globalThis.fetch;let options;
globalThis.fetch=async (_url,opts)=>{options=opts;return Response.json({data:[]});};
const {getActiveBanners}=load("apps/portal-web/src/lib/banners.ts");
assert.deepEqual(await getActiveBanners(),[]);assert.equal(options.cache,"no-store");assert.ok(options.signal);
globalThis.fetch=async()=>new Response(null,{status:503});await assert.rejects(getActiveBanners);
globalThis.fetch=async()=>Response.json({invalid:true});await assert.rejects(getActiveBanners);
// Render the actual slider with an old index after 3 slides shrink to 2/1/0.
cache.set("react",{exports:{...React,useState:initial=>[typeof initial==="number"?2:initial,()=>{}],useEffect:()=>{},useRef:value=>({current:value})}});
const {TechwindHeroSlider}=load("apps/portal-web/src/components/techwind/hero-slider.tsx");
const slides=publicBannerSlides({data:[item,{...item,id:"second",title:"Kedua"}]});
let html=renderToStaticMarkup(React.createElement(TechwindHeroSlider,{slides}));assert.match(html,/Slide 1 dari 2/);
html=renderToStaticMarkup(React.createElement(TechwindHeroSlider,{slides:slides.slice(0,1)}));assert.doesNotMatch(html,/Slide berikutnya/);
assert.equal(renderToStaticMarkup(React.createElement(TechwindHeroSlider,{slides:[]})),"");
// Exercise polling, focus refresh, fail-closed outage, and cleanup without a browser or new dependencies.
let effect,states=[],hook=0,interval,cleared=false;const listeners=new Map();
cache.set("react",{exports:{...React,useState:initial=>{const index=hook++;states[index]=initial;return[initial,value=>{states[index]=value;}];},useEffect:callback=>{effect=callback;}}});
const {HomepageBanners}=load("apps/portal-web/src/components/techwind/homepage-banners.tsx");
globalThis.window={setInterval:callback=>{interval=callback;return 1;},clearInterval:()=>{cleared=true;},setTimeout,clearTimeout,addEventListener:(name,callback)=>listeners.set(name,callback),removeEventListener:name=>listeners.delete(name)};
globalThis.document={visibilityState:"visible",addEventListener:(name,callback)=>listeners.set(name,callback),removeEventListener:name=>listeners.delete(name)};
let response={slides:slides.slice(0,1)};globalThis.fetch=async()=>Response.json(response);
HomepageBanners({initialSlides:slides});const dispose=effect();await new Promise(setImmediate);assert.equal(states[0].length,1);
response={slides:[]};interval();await new Promise(setImmediate);assert.deepEqual(states[0],[]);
response={slides};listeners.get("focus")();await new Promise(setImmediate);assert.equal(states[0].length,2);
globalThis.fetch=async()=>new Response(null,{status:503});interval();await new Promise(setImmediate);assert.deepEqual(states[0],[]);
dispose();assert.equal(cleared,true);assert.equal(listeners.size,0);
globalThis.fetch=originalFetch;delete globalThis.window;delete globalThis.document;
const page=fs.readFileSync(path.join(root,"apps/portal-web/src/app/page.tsx"),"utf8");assert.doesNotMatch(page,/heroSlides|\/techwind\/hero\/bg0/);assert.match(page,/HomepageBanners initialSlides/);
console.log("PASS: active-only/empty/order/URL model; no-store/error fetch; slider shrink 3->2->1->0; polling/focus/outage/cleanup; no static fallback");
