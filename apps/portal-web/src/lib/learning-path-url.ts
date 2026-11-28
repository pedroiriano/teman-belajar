export function allowedLearningPathUrl(value?: string, moodleBaseURL?: string) {
  if (!value || value.includes("\\")) return false;
  if (value.startsWith("/")) return /^\/(knowledge|microlearning|webinars)\/[A-Za-z0-9][A-Za-z0-9_\-/]*(?:\?[^#]*)?$/.test(value);
  try {
    const url = new URL(value);
    return !!moodleBaseURL && !url.username && !url.password && ["http:", "https:"].includes(url.protocol) && url.origin === new URL(moodleBaseURL).origin;
  } catch { return false; }
}
