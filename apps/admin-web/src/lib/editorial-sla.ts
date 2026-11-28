export const EDITORIAL_SLA_HOURS = 48; // 2x24 jam
export const EDITORIAL_SLA_WARNING_HOURS = 36; // 75% dari batas SLA

export type EditorialSLAState = "on_track" | "at_risk" | "breached" | "not_applicable";

export interface EditorialSLAEvaluation {
  state: EditorialSLAState;
  elapsedHours: number;
  remainingHours: number;
  label: string;
  badgeClass: string;
}

export interface EditorialSLASummary {
  targetHours: number;
  activeCount: number;
  onTrackCount: number;
  atRiskCount: number;
  breachedCount: number;
  compliancePercent: number;
  avgWaitHours: number;
}

export function evaluateEditorialSLA(
  updatedAt?: string,
  status?: string,
  nowMs: number = Date.now()
): EditorialSLAEvaluation {
  if (status !== "in_review" || !updatedAt) {
    return {
      state: "not_applicable",
      elapsedHours: 0,
      remainingHours: EDITORIAL_SLA_HOURS,
      label: "Di luar antrean tinjau",
      badgeClass: "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300",
    };
  }

  const parsed = Date.parse(updatedAt);
  if (Number.isNaN(parsed)) {
    return {
      state: "on_track",
      elapsedHours: 0,
      remainingHours: EDITORIAL_SLA_HOURS,
      label: "Target 48 jam",
      badgeClass: "bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-800/50",
    };
  }

  const elapsedHours = Math.max(0, (nowMs - parsed) / 3_600_000);
  const remainingHours = EDITORIAL_SLA_HOURS - elapsedHours;

  if (elapsedHours > EDITORIAL_SLA_HOURS) {
    const overdue = Math.max(1, Math.round(elapsedHours - EDITORIAL_SLA_HOURS));
    return {
      state: "breached",
      elapsedHours,
      remainingHours,
      label: `Lewat SLA (+${overdue}j)`,
      badgeClass: "bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-800/50",
    };
  }

  if (elapsedHours >= EDITORIAL_SLA_WARNING_HOURS) {
    const left = Math.max(1, Math.ceil(remainingHours));
    return {
      state: "at_risk",
      elapsedHours,
      remainingHours,
      label: `Mendekati batas (${left}j)`,
      badgeClass: "bg-yellow-50 text-yellow-800 border border-yellow-200 dark:bg-yellow-500/15 dark:text-yellow-200 dark:border-yellow-800/50",
    };
  }

  const left = Math.max(1, Math.ceil(remainingHours));
  return {
    state: "on_track",
    elapsedHours,
    remainingHours,
    label: `Tepat waktu (sisa ${left}j)`,
    badgeClass: "bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-800/50",
  };
}

export function summarizeEditorialSLA(
  items: Array<{ status?: string; updated_at?: string }>,
  nowMs: number = Date.now()
): EditorialSLASummary {
  let activeCount = 0;
  let onTrackCount = 0;
  let atRiskCount = 0;
  let breachedCount = 0;
  let totalElapsed = 0;

  for (const item of items) {
    if (item.status !== "in_review") continue;
    activeCount++;
    const ev = evaluateEditorialSLA(item.updated_at, item.status, nowMs);
    totalElapsed += ev.elapsedHours;
    if (ev.state === "breached") breachedCount++;
    else if (ev.state === "at_risk") atRiskCount++;
    else onTrackCount++;
  }

  const compliant = onTrackCount + atRiskCount;
  const compliancePercent =
    activeCount > 0 ? Math.round((compliant / activeCount) * 1000) / 10 : 100;
  const avgWaitHours =
    activeCount > 0 ? Math.round((totalElapsed / activeCount) * 10) / 10 : 0;

  return {
    targetHours: EDITORIAL_SLA_HOURS,
    activeCount,
    onTrackCount,
    atRiskCount,
    breachedCount,
    compliancePercent,
    avgWaitHours,
  };
}
