import type { KeyboardEvent } from "react";

const rows = "a[href], button:not(:disabled), [role=option], [tabindex='0']";

/** The arrow keys in a list on the desk (design system 06, The desk's keys): Up and Down move the focus from row to
 * row, and Return opens the row as a click does. Typing in a field inside the list keeps its arrows. */
export function arrowKeys(e: KeyboardEvent<HTMLElement>, selector = rows) {
  if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
  if (e.metaKey || e.ctrlKey || e.altKey) return;
  if (e.target instanceof HTMLElement && e.target.closest("input, textarea, select, [contenteditable]"))
    return;
  const all = [...e.currentTarget.querySelectorAll<HTMLElement>(selector)];
  const at = all.indexOf(document.activeElement as HTMLElement);
  const next = at < 0 ? all[0] : all[at + (e.key === "ArrowDown" ? 1 : -1)];
  if (!next) return;
  e.preventDefault();
  next.focus();
}

const paneRows = ".thread, .frow, .srow2, .slot";

/** The arrow keys in the pane beside the chat: only its lists' rows (threads, files, schedules) take them. */
export function paneArrowKeys(e: KeyboardEvent<HTMLElement>) {
  arrowKeys(e, paneRows);
}
