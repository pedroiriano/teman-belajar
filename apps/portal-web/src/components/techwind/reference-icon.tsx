import { PortalIcon, type PortalIconName } from "@/components/portal-icon";
const names: Record<string, PortalIconName> = {
  "ri-code-s-slash-line": "document", "ri-pie-chart-line": "grid",
  "ri-shield-check-line": "shield", "ri-award-line": "graduation",
  "ri-megaphone-line": "news", "ri-team-line": "users",
  "ri-book-open-line": "book", "ri-user-smile-line": "user",
  "ri-time-line": "calendar", "ri-star-smile-line": "star",
  "ri-star-line": "star", "ri-star-fill": "star",
};
/** Translate vendor font-icon references into the existing SVG icon runtime. */
export function TechwindReferenceIcon({ name, className }: { name: string; className?: string }) {
  return <PortalIcon name={names[name] ?? "sparkles"} className={className ?? "h-6 w-6"} />;
}
