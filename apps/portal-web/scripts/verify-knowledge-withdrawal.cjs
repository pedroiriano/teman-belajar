const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const ts=require('typescript');
const output=ts.transpileModule(fs.readFileSync('src/app/knowledge/[slug]/page.tsx','utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,jsx:ts.JsxEmit.ReactJSX,target:ts.ScriptTarget.ES2022}}).outputText;
const exportsObject={};let calls=0;
vm.runInNewContext(output,{exports:exportsObject,require:path=>path==='next/navigation'?{notFound:()=>{throw new Error('NOT_FOUND');}}:{},process:{env:{PORTAL_API_INTERNAL_URL:'http://api'}},AbortSignal,
 fetch:async(url,options)=>{calls++;assert.equal(options.cache,'no-store');assert.equal(options.redirect,'manual');assert(options.signal);return{ok:false,status:404};}});
(async()=>{
 const params=Promise.resolve({slug:'withdrawn-article'});
 await assert.rejects(exportsObject.default({params}),/NOT_FOUND/);
 assert.equal((await exportsObject.generateMetadata({params})).title,'Artikel tidak ditemukan');
 assert.equal(calls,2);
 for(const file of ['src/app/knowledge/page.tsx','src/app/knowledge/topics/[id]/page.tsx']){
  const source=fs.readFileSync(file,'utf8');assert(!source.includes('revalidate:'),file);assert(source.includes('cache: "no-store"'),file);
 }
 console.log('PASS withdrawn Knowledge detail/metadata fail closed; public lists bypass stale cache');
})().catch(error=>{console.error(error);process.exitCode=1;});
