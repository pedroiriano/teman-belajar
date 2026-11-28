import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';
let mode = 'ok', directory = 'ok';
let roles = ['Portal Administrator'];
let calls = [];
const account = {id:'870d4dbb-9195-4c2a-89b7-d0b3eddce3fb', email:'learner@example.invalid', enabled:true};
const json = (value, status=200) => new Response(JSON.stringify(value), {status, headers:{'Content-Type':'application/json'}});
async function backend(url, init) {
  calls.push({url, body:init?.body});
  if (mode === 'empty') return json({data:[]});
  if (mode === 'options') return json({data:[{slug:'real',title:'Real',cohorts:[{id:'active',label:'Active',status:'scheduled'}, {id:'cancelled',label:'Cancelled',status:'cancelled'}, {id:'old',label:'Old',status:'scheduled',ends_at:'2020-01-01'}]}]});
  if (mode === 'outage' || mode === 'manual-outage') return json({detail:'Moodle belum tersedia'},503);
  if (url.includes('/fail/')) return json({detail:'Conflict'},409);
  return json({id:'enrollment',status:'confirmed'});
}
function load(path) {
  const source=fs.readFileSync(new URL(path,import.meta.url),'utf8');
  const testModule={exports:{}};
  const require=(name) => {
    if(name==='next/cache') return {revalidatePath:()=>{}};
    if(name==='next-auth/next') return {getServerSession:async()=>({roles})};
    if(name==='@/lib/auth') return {authOptions:{}};
    if(name==='@/lib/server-auth') return {getServerAccessToken:async()=>'fixture'};
    if(name==='@/lib/keycloak-admin') return {kcAdminFetch:async url=>{
      assert.ok(url.includes('exact=true') && url.includes('max=2'));
      return directory==='outage'?json({},503):json(directory==='duplicate'?[account,account]:directory==='disabled'?[{...account,enabled:false}]:[account]);
    }};
    throw Error(`Unexpected import ${name}`);
  };
  vm.runInNewContext(ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText,
    {exports:testModule.exports,module:testModule,require,fetch:backend,URLSearchParams,AbortSignal,process:{env:{}},console:{error:()=>{}},Set,Date});
  return testModule.exports;
}
const actions=load('../src/app/actions/enrollments.ts');
const input={user_name:'UAT',user_email:account.email,program_slug:'real',cohort_id:'active'};
assert.equal((await actions.manualEnrollAction(input)).success,true);
assert.equal(JSON.parse(calls[0].body).user_subject,account.id);
for(const failure of ['disabled','duplicate','outage']) {
  directory=failure;calls=[];
  assert.equal((await actions.manualEnrollAction(input)).success,false);
  assert.equal(calls.length,0,'unresolved accounts must not reach enrollment API');
}
directory='ok';mode='manual-outage';
assert.equal((await actions.manualEnrollAction(input)).retryRequired,true);
mode='ok';calls=[];
const bulk=await actions.bulkConfirmEnrollmentsAction(['ok','fail','ok']);
assert.equal(bulk.success,false);assert.equal(bulk.count,1,JSON.stringify({bulk,calls}));assert.equal(bulk.failedIds.join(','),'fail');assert.equal(calls.length,2);
const rejected=await actions.bulkRejectEnrollmentsAction(['ok','fail'],'UAT reason');
assert.equal(rejected.success,false);assert.equal(rejected.count,1);
mode='outage';assert.ok((await actions.getEnrollmentsAction()).error);
const options=load('../src/app/actions/training-programs.ts');
mode='empty';calls=[];
const empty=await options.getTrainingProgramOptionsAction();
assert.equal(empty.success,true);assert.equal(empty.programs.length,0);assert.equal(calls.length,1);
mode='options';const actual=await options.getTrainingProgramOptionsAction();
assert.equal(actual.programs[0].cohorts.map(c=>c.id).join(','),'active');
mode='outage';assert.equal((await options.getTrainingProgramOptionsAction()).success,false);
const page=fs.readFileSync(new URL('../src/app/dashboard/enrollments/page.tsx',import.meta.url),'utf8');
assert.ok(!page.includes('DEFAULT_PROGRAM_OPTIONS') && page.includes('res.failedIds') && page.includes('loadError'));
roles=['Learner'];calls=[];
assert.equal((await actions.manualEnrollAction(input)).success,false);assert.equal(calls.length,0);
console.log('PASS manual canonical subject, directory failure/ambiguity, sync retry, bulk partial failure, live options and empty/error');


