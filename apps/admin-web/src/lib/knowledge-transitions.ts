// UI projection of knowledge.CanTransitionWithRoles. The API remains authoritative.
export type KnowledgeStatus = "draft" | "in_review" | "approved" | "published" | "rejected" | "archived";

export function knowledgeTransitions(status: KnowledgeStatus, roles: readonly string[]) {
  const editor = roles.includes("Portal Administrator") || roles.includes("Content Editor");
  const reviewer = roles.includes("Portal Administrator") || roles.includes("Reviewer");
  const actions: { status: KnowledgeStatus; label: string }[] = [];
  switch (status) {
    case "draft":
      if (editor) actions.push({ status: "in_review", label: "Ajukan Peninjauan" });
      if (editor || reviewer) actions.push({ status: "archived", label: "Arsipkan Artikel" });
      break;
    case "in_review":
      if (reviewer) actions.push({ status: "approved", label: "Setujui Naskah" }, { status: "draft", label: "Kembalikan ke Draf" });
      break;
    case "approved":
      if (reviewer) actions.push({ status: "published", label: "Terbitkan Artikel" });
      if (editor || reviewer) actions.push({ status: "draft", label: "Kembalikan ke Draf" });
      break;
    case "published":
      if (editor || reviewer) actions.push({ status: "archived", label: "Arsipkan Artikel" });
      break;
    case "archived":
      if (editor) actions.push({ status: "draft", label: "Pulihkan sebagai Draf" });
      break;
  }
  return actions;
}
