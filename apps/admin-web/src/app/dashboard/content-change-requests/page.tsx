import { ContentChangeWorkspace } from "@/components/content-change-workspace";
import { contentChangeModules, type ContentChangeType } from "@/lib/content-change-types";

export default async function ContentChangeRequestsPage({searchParams}:{searchParams:Promise<{entity_type?:string|string[];entity_id?:string|string[];request_id?:string|string[]}>}) {
  const raw=await searchParams;
  const query={entity_type:typeof raw.entity_type === "string" ? raw.entity_type : "",entity_id:typeof raw.entity_id === "string" ? raw.entity_id : ""};
  const initialType=query.entity_type && Object.hasOwn(contentChangeModules,query.entity_type) ? query.entity_type as ContentChangeType : "news";
  const initialId=/^(?:[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|[1-9][0-9]{0,18})$/i.test(query.entity_id || "") ? query.entity_id?.toLowerCase() || "" : "";
  const requestId=typeof raw.request_id==="string"&&/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(raw.request_id)?raw.request_id.toLowerCase():"";
  return <ContentChangeWorkspace initialType={initialType} initialId={initialId} initialRequestId={requestId} />;
}
