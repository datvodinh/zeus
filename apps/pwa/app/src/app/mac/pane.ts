// Whether the pane beside the chat was open, kept for this window as the Mac keeps it per window.
const key = "pane";

export const paneOpen = (): boolean => sessionStorage.getItem(key) === "1";

export function setPaneOpen(on: boolean) {
  sessionStorage.setItem(key, on ? "1" : "0");
}

/** The project whose chat was open last: the main column falls back to it under Inbox's palette and Settings. */
export const lastProject = (): string => localStorage.getItem("lastProject") ?? "";

export function setLastProject(id: string) {
  if (id) localStorage.setItem("lastProject", id);
}

/** The pane's width (design system 03, The pane): 400 until you drag its edge, never under 320, the main column never under 400. */
export const PANE = { base: 400, min: 320, main: 400 };

export function paneWidth(): number {
  const n = Number(localStorage.getItem("paneWidth"));
  return n > 0 ? Math.round(n) : PANE.base;
}

export function setPaneWidth(width: number) {
  localStorage.setItem("paneWidth", String(Math.round(width)));
}

/** The width the pane takes in a window this wide, beside a sidebar this wide (0 when it is tucked away). */
export function clampPane(width: number, win: number, side: number): number {
  const max = Math.max(PANE.min, win - side - PANE.main);
  return Math.round(Math.min(Math.max(width, PANE.min), max));
}
