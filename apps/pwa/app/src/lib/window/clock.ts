export function startClock(root = document.documentElement) {
  const { hour12 } = new Intl.DateTimeFormat([], { hour: "numeric" }).resolvedOptions();
  root.toggleAttribute("data-halves", hour12 === true);
}
