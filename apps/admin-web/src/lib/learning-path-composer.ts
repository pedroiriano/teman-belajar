import type { LearningPathItemInput } from "@/app/actions/learning-paths";

export function normalizeLearningPathSteps(items:LearningPathItemInput[]) {
  return items.map(item=>({...item,prerequisite_keys:item.prerequisite_keys ?? []}));
}

export function removeLearningPathStep(items: LearningPathItemInput[], key: string) {
  return items.filter(item => item.key !== key).map(item => ({ ...item, prerequisite_keys: item.prerequisite_keys.filter(value => value !== key) }));
}

export function learningPathStepsError(items: LearningPathItemInput[]): string | null {
  if (!items.length || items.length > 50) return "Susun 1–50 langkah dalam jalur belajar.";
  if (!items.some(item => item.required)) return "Pilih minimal satu langkah wajib agar progres jalur dapat dihitung.";
  const byKey = new Map(items.map(item => [item.key, item]));
  const visiting = new Set<string>(), visited = new Set<string>();
  function visit(key: string): boolean {
    if (visiting.has(key)) return false;
    if (visited.has(key)) return true;
    const item = byKey.get(key);
    if (!item) return false;
    visiting.add(key);
    for (const pre of item.prerequisite_keys) {
      if (item.required && !byKey.get(pre)?.required) return false;
      if (!visit(pre)) return false;
    }
    visiting.delete(key); visited.add(key); return true;
  }
  return items.every(item => visit(item.key)) ? null : "Prasyarat tidak boleh berputar atau hilang. Langkah wajib harus memiliki prasyarat yang juga wajib.";
}
