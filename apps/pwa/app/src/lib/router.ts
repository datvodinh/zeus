import { useSyncExternalStore } from "react";
import { flushSync } from "react-dom";

const routeListeners = new Set<() => void>();

/** The phone tab bar's own pages (`/search` is Projects with its field focused): moving between them has no motion,
 * as on the iPhone. */
export const tabPaths: ReadonlySet<string> = new Set(["/", "/search", "/inbox", "/schedules", "/machines"]);

function tell() {
  for (const f of routeListeners) f();
}

/** Shows the new page with the move's motion (motion.css): a push slides in, a pop slides back. */
function swap(dir: "push" | "pop", from: string, to: string) {
  if (!("startViewTransition" in document) || (tabPaths.has(from) && tabPaths.has(to))) return tell();
  document.documentElement.dataset.nav = dir;
  document.startViewTransition(() => flushSync(tell));
}

let shown = location.pathname;
window.addEventListener("popstate", () => {
  const from = shown;
  shown = location.pathname;
  swap("pop", from, shown);
});

export function navigate(to: string, replace = false) {
  if (to === location.pathname + location.search) return;
  const from = location.pathname;
  if (replace) history.replaceState(null, "", to);
  else history.pushState(null, "", to);
  shown = location.pathname;
  if (replace) return tell();
  // Going up to a page above this one reads as going back.
  swap(from.startsWith(`${shown}/`) || (shown === "/" && from !== "/") ? "pop" : "push", from, shown);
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
