// Generated from packages/ui/tab-keyboard.ts by scripts/sync-ui-behavior.mjs.
/** Neutral keyboard behavior for horizontal, automatically activated tabs. */
export function handleTabKeyboard(event: { key: string; currentTarget: HTMLElement; target: EventTarget; preventDefault(): void }) {
  if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
  const tabs = Array.from(event.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]')).filter(tab => !tab.disabled);
  const index = tabs.findIndex(tab => tab === event.target);
  if (index < 0 || !tabs.length) return;
  event.preventDefault();
  const next = event.key === "Home" ? 0 : event.key === "End" ? tabs.length - 1 : (index + (event.key === "ArrowRight" ? 1 : -1) + tabs.length) % tabs.length;
  tabs[next].focus();
  tabs[next].click();
}
