import type { ScheduleEvent, ScheduleModule, ScheduleStatus } from "@/types/schedule";

export function scheduleEventFromApi(value: unknown): ScheduleEvent {
  if (!value || typeof value !== "object") throw new Error("Invalid schedule response");
  const row = value as Record<string, unknown>;
  const text = (snake: string, camel = snake) => typeof row[snake] === "string" ? row[snake] as string : typeof row[camel] === "string" ? row[camel] as string : "";
  const targetDate = text("target_date", "targetDate"), targetTime = text("target_time", "targetTime");
  if (!text("id") || !/^\d{4}-\d{2}-\d{2}$/.test(targetDate) || !/^\d{2}:\d{2}/.test(targetTime)) throw new Error("Invalid schedule date response");
  return {
    id: text("id"), title: text("title"), module: text("module") as ScheduleModule,
    targetDate, targetTime: targetTime.slice(0, 5), status: text("status") as ScheduleStatus,
    statusLabel: text("status_label", "statusLabel"), owner: text("owner"),
    entityId: text("entity_id", "entityId"), entityType: text("entity_type", "entityType"),
    cohortLabel: text("cohort_label", "cohortLabel"), description: text("description"),
    participantsCount: Number(row.participants_count ?? row.participantsCount ?? 0),
    hasConflict: (row.has_conflict ?? row.hasConflict) === true,
    conflictDetails: text("conflict_details", "conflictDetails"),
    executedAt: text("executed_at", "executedAt"), failureReason: text("failure_reason", "failureReason"),
  };
}
