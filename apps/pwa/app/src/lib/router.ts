import { useSyncExternalStore } from "react";
import { flushSync } from "react-dom";

const routeListeners = new Set<() => void>();

/** The phone tab bar's own pages (`/search` is Projects with its field focused): moving between them has no motion,
 * as on the iPhone. */
export const tabPaths: ReadonlySet<string> = new Set(["/", "/search", "/inbox", "/schedules", "/machines"]);

function tell() {
  for (const f of routeListeners) f();
}

/** Shows the new page with the move's motion (motion.css): a push slides in, a pop slides back. A window that moves
 * its own layout for this change (the wide window's pane, `data-moving`) is left to it: the browser draws no move. */
function swap(dir: "push" | "pop", from: string, to: string) {
  if (!("startViewTransition" in document) || (tabPaths.has(from) && tabPaths.has(to))) return tell();
  document.documentElement.dataset.nav = dir;
  const move: { skipTransition(): void } | undefined = document.startViewTransition(() => {
    flushSync(tell);
    if (document.querySelector("[data-moving]")) queueMicrotask(() => move?.skipTransition());
  });
}

export const isSettingsPath = (p: string) => p === "/settings" || p.startsWith("/settings/");

let shown = location.pathname;

/** The page Settings opened over, kept in its history entry: it stays under the window and is where closing it
 * returns. "" when Settings was opened by its address. */
export const pageUnderSettings = (): string =>
  isSettingsPath(location.pathname) ? ((history.state as { under?: string } | null)?.under ?? "") : "";

window.addEventListener("popstate", () => {
  const from = shown;
  shown = location.pathname;
  swap("pop", from, shown);
});

/** `back`: the move is the page's own Back, so it reads as going back wherever the address leads. */
export function navigate(to: string, replace = false, back = false) {
  if (to === location.pathname + location.search) return;
  const from = location.pathname;
  const into = isSettingsPath(to.split("?")[0] as string);
  const state = into ? { under: isSettingsPath(from) ? pageUnderSettings() : from } : null;
  if (replace) history.replaceState(state, "", to);
  else history.pushState(state, "", to);
  shown = location.pathname;
  if (replace) return tell();
  // Going up to a page above this one reads as going back.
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

/** Matches "/p/:project/threads" style patterns. */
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
