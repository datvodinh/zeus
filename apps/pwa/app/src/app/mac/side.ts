import { isApple } from "../../lib/window/appearance.ts";
import { PANE } from "./pane.ts";

/** The icons of the app's places, which stand at the window's edge in every state. */
export const STRIP = 52;

/** The list beside them: the projects, what waits in the Inbox, the agents or the keys. */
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

export const sideTip = (does: "Hide" | "Show") => `${does} Sidebar (${isApple() ? "⌃⌘S" : "Ctrl Alt S"})`;

/** The agents and the keys keep the addresses they had under Machines, so they come before it. */
const homes = ["/inbox", "/schedules", "/machines/agents", "/machines/connections", "/machines"] as const;

export type Spot = "/" | (typeof homes)[number];

/** Which icon of the strip an address belongs to. */
export const placeOf = (path: string): Spot => homes.find((home) => `${path}/`.startsWith(`${home}/`)) ?? "/";

interface SideNow {
  hidden: boolean;
  gives: boolean;
  slid: boolean;
  /** Nothing waits in the Inbox. */
  clear: boolean;
  /** There is no key yet. */
  keyless: boolean;
}

export const isOpen = (side: ReturnType<typeof sideOf>): boolean => !side || side === "over";

/** Only the projects are yours to hide, and only they give way for a pane or a page that needs the window. The Inbox and
 *  the keys have a list while something is in it. */
export function sideOf(spot: Spot, projects: SideNow) {
  if (spot === "/inbox") return projects.clear ? "hidden" : undefined;
  if (spot === "/machines/connections") return projects.keyless ? "hidden" : undefined;
  if (spot === "/machines/agents") return undefined;
  if (spot !== "/") return "none";
  if (projects.gives) return projects.slid ? "over" : "tucked";
  return projects.hidden ? "hidden" : undefined;
}
