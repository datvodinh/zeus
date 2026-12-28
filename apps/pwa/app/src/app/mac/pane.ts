import { lastKey } from "../../lib/window/inspector.ts";

type PaneKind = "chat" | "agenda" | "machines";

export const kindOf = (home: string): PaneKind =>
  home.startsWith("/p/") ? "chat" : home.startsWith("/schedules") ? "agenda" : "machines";

const openKey = (kind: PaneKind) => (kind === "chat" ? "pane" : `pane:${kind}`);

export const paneOpen = (kind: PaneKind = "chat"): boolean => sessionStorage.getItem(openKey(kind)) === "1";

export function setPaneOpen(on: boolean, kind: PaneKind = "chat") {
  sessionStorage.setItem(openKey(kind), on ? "1" : "0");
}

export function setLastPane(home: string, path: string) {
  sessionStorage.setItem(lastKey(home), path);
}

export function paneOf(home: string, first?: string): string | undefined {
  return sessionStorage.getItem(lastKey(home)) ?? (kindOf(home) === "chat" ? `${home}/threads` : first);
}

export const addressOf = (home: string): string => (paneOpen(kindOf(home)) && paneOf(home)) || home;

export const lastProject = (): string => localStorage.getItem("lastProject") ?? "";

export function setLastProject(id: string) {
  if (id) localStorage.setItem("lastProject", id);
}

export const PANE = { base: 400, wide: 560, min: 320, main: 400, rim: 8 };

const widthKey = (wide: boolean) => (wide ? "paneWideWidth" : "paneWidth");

export function paneWidth(wide = false): number {
  const n = Number(localStorage.getItem(widthKey(wide)));
  return n > 0 ? Math.round(n) : wide ? PANE.wide : PANE.base;
}

export function setPaneWidth(width: number, wide = false) {
  localStorage.setItem(widthKey(wide), String(Math.round(width)));
}

export function clampPane(width: number, win: number, side: number): number {
  const max = Math.max(PANE.min, win - side - PANE.main);
  return Math.round(Math.min(Math.max(width, PANE.min), max));
}
