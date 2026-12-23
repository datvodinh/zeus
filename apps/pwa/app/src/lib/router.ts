import { useSyncExternalStore } from "react";
import { flushSync } from "react-dom";
import { isDesk } from "./window/appearance.ts";

const routeListeners = new Set<() => void>();

const tabPaths: ReadonlySet<string> = new Set(["/", "/inbox", "/schedules", "/machines", "/machines/agents"]);

export const isTab = (path: string): boolean => tabPaths.has(path) || path.startsWith("/inbox/");

function tell() {
  for (const f of routeListeners) f();
}

function swap(dir: "push" | "pop", from: string, to: string) {
  const root = document.documentElement;
  root.dataset.nav = dir;
  root.style.setProperty("--deep", dir === "push" ? "1" : "-1");
  const tabs = isTab(from) && isTab(to);
  if (!("startViewTransition" in document) || isDesk() || tabs) return tell();
  document.startViewTransition(() => flushSync(tell));
}

export const isSettingsPath = (p: string) => p === "/settings" || p.startsWith("/settings/");

let shown = location.pathname;

interface Kept {
  under?: string;
  from?: string;
}

const kept = (): Kept => (history.state as Kept | null) ?? {};

export const pageUnderSettings = (): string =>
  isSettingsPath(location.pathname) ? (kept().under ?? "") : "";

export function backTo(home: string, plain = ""): () => void {
  const { from } = kept();
  return () => (from && from !== plain ? history.back() : navigate(home, !from, true));
}

window.addEventListener("popstate", () => {
  const from = shown;
  shown = location.pathname;
  swap("pop", from, shown);
});

export function navigate(to: string, replace = false, back = false) {
  if (to === location.pathname + location.search) return;
  const from = location.pathname;
  const into = isSettingsPath(to.split("?")[0] as string);
  const state: Kept = { from: replace ? kept().from : from };
  if (into) state.under = isSettingsPath(from) ? pageUnderSettings() : from;
  if (replace) history.replaceState(state, "", to);
  else history.pushState(state, "", to);
  shown = location.pathname;
  if (replace) return tell();
  const up = back || from.startsWith(`${shown}/`) || (shown === "/" && from !== "/");
  swap(up ? "pop" : "push", from, shown);
}

export function usePath(): string {
  return useSyncExternalStore(
    (f) => {
      routeListeners.add(f);
      return () => routeListeners.delete(f);
    },
    () => location.pathname,
  );
}

export function match(pattern: string, path: string): Record<string, string> | null {
  const a = pattern.split("/").filter(Boolean);
  const b = path.split("/").filter(Boolean);
  if (a.length !== b.length) return null;
  const out: Record<string, string> = {};
  for (let i = 0; i < a.length; i++) {
    const p = a[i] as string;
    const v = b[i] as string;
    if (p.startsWith(":")) out[p.slice(1)] = decodeURIComponent(v);
    else if (p !== v) return null;
  }
  return out;
}
