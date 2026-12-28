import { PANE } from "./pane.ts";

/** The icons of the app's places, which stand at the window's edge in every state. */
export const STRIP = 52;

/** The list beside them: the projects, or in the Inbox what waits. */
export const SIDE = { base: 260, min: 220, max: 340 };

/** Beside the list the page keeps its least width, and a pane that is open its own. */
export function clampSide(width: number, win = Number.POSITIVE_INFINITY, paned = false): number {
  const room = win - STRIP - PANE.main - (paned ? PANE.min : 0);
  return Math.round(Math.max(SIDE.min, Math.min(width, SIDE.max, room)));
}

export function sideWidth(): number {
  const n = Number(localStorage.getItem("listWidth"));
  return n > 0 ? clampSide(n) : SIDE.base;
}

export function setSideWidth(width: number) {
  localStorage.setItem("listWidth", String(clampSide(width)));
}

export const sideHidden = (): boolean => localStorage.getItem("sideHidden") === "1";

export function setSideHidden(hidden: boolean) {
  localStorage.setItem("sideHidden", hidden ? "1" : "0");
}

export type Spot = "/" | "/inbox" | "/schedules" | "/machines";

/** Which icon of the strip an address belongs to. */
export const placeOf = (path: string): Spot =>
  (["/inbox", "/schedules", "/machines"] as const).find((home) => `${path}/`.startsWith(`${home}/`)) ?? "/";

interface SideNow {
  hidden: boolean;
  gives: boolean;
  slid: boolean;
  /** Nothing waits in the Inbox. */
  clear: boolean;
}

/** Only the projects are yours to hide, and only they give way for a pane or a page that needs the window. The Inbox has a
 *  list while something waits. */
export function sideOf(spot: Spot, projects: SideNow) {
  if (spot === "/inbox") return projects.clear ? "hidden" : undefined;
  if (spot !== "/") return "none";
  if (projects.gives) return projects.slid ? "over" : "tucked";
  return projects.hidden ? "hidden" : undefined;
}
