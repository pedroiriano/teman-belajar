const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const ts=require('typescript');
const source=fs.readFileSync('src/app/page.tsx','utf8');
const compiled=ts.transpileModule(source,{compilerOptions:{jsx:ts.JsxEmit.ReactJSX,module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;
const empty=()=>({data:[],pagination:{total:0},total:0});
async function render(data={}) {
 const exportsObject={};const captured={};
 const component=name=>props=>{captured[name]=props;return null;};
 const mocks={
  'next/link':{default:component('Link')},
  '@/components/portal-icon':{PortalIcon:component('PortalIcon')},
  '@/components/techwind':new Proxy({formatDate:value=>value},{get:(obj,key)=>obj[key]||component(key)}),
  '@/components/techwind/homepage-banners':{HomepageBanners:component('HomepageBanners')},
  '@/lib/banners':{getActiveBanners:async()=>[]},
  '@/lib/platform-configuration':{publicMediaPath:()=>null,getPublicPlatformConfiguration:async()=>({homepage:{sections:[]},banner:{enabled:false}})},
 };
 for(const [path,fn,key] of [['faqs','getPublicFAQs','faq'],['training-programs','listTrainingPrograms','training'],['microlearning','listMicrolearning','micro'],['learning-paths','listLearningPaths','paths'],['media-gallery','listMediaCollections','media'],['recommendations','getCuratedRecommendations','recommendations']])mocks[`@/lib/${path}`]={[fn]:async()=>data[key]||empty()};
 const jsx=(type,props)=>({type,props});
 vm.runInNewContext(compiled,{exports:exportsObject,require:id=>id==='react/jsx-runtime'?{jsx,jsxs:jsx}:mocks[id]||{},process:{env:{PORTAL_API_INTERNAL_URL:'http://api'}},AbortSignal,fetch:async url=>({ok:!(url.includes('/news')&&data.newsError),json:async()=>empty()})});
 const tree=await exportsObject.default();
 const messages=[];const links=[];const cards=[];
 function visit(node){if(node==null)return;if(Array.isArray(node)){node.forEach(visit);return;}if(typeof node==='string'){messages.push(node);return;}if(typeof node.type==='function'){
  if(node.type.name==='ContentState'){visit(node.type(node.props));return;}
  if(node.props.href)links.push(node.props.href);
  if(node.props.category)cards.push(node.props);
  node.type(node.props);
 }visit(node.props?.children);}
 visit(tree);return{captured,messages,links,cards};
}
(async()=>{
 const zero=await render();
 assert.equal(zero.cards.length,0);assert(zero.captured.ImpactCounterSection.stats.every(stat=>stat.value==='0'));
 assert(!zero.captured.CommunityTestimonialsSection);assert.equal(zero.captured.TechwindFaqSection.faqs.length,0);
 assert(zero.messages.some(message=>message.includes('Belum ada berita')));
 const partial=await render({training:{data:[{id:'actual',slug:'real-program',title:'Real Program',courses:[]}],pagination:{total:126}},micro:{...empty(),error:true},newsError:true});
 assert.equal(partial.captured.ImpactCounterSection.stats[0].value,'126');
 assert.equal(partial.captured.ImpactCounterSection.stats[1].value,'Belum tersedia');
 assert(partial.links.includes('/training-programs/real-program'));
 assert(partial.messages.some(message=>message.includes('Berita belum dapat dimuat')));
 assert.equal(partial.cards.length,1);assert.equal(partial.cards[0].instructorName,undefined);
 for(const phrase of ['fallbackCourses','fallbackFaqs','98.5%','1.250+','Math.max(totalModulesCount','CommunityTestimonialsSection'])assert(!source.includes(phrase),phrase);
 console.log('PASS homepage actual totals/links, zero-content, partial outage, no demo content/personas');
})().catch(error=>{console.error(error);process.exitCode=1;});
