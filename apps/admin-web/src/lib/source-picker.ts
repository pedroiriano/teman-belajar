type SourceIdentity = {kind:string;source_ref:string};

export function retainSelectedSource<T extends SourceIdentity>(items:T[], selected:T|null):T[] {
  if (!selected || items.some(item => item.kind===selected.kind && item.source_ref===selected.source_ref)) return items;
  return [selected,...items];
}

// A query change invalidates the request immediately, even during the debounce.
export function latestSourceRequest() {
  let current=0;
  return {begin:()=>++current, invalidate:()=>{current++;}, accepts:(request:number)=>request===current};
}
