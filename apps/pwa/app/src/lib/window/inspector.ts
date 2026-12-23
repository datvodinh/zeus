import { useEffect, useSyncExternalStore } from "react";

const LAST = "pane:last:";
export const lastKey = (home: string) => `${LAST}${home}`;

export function forgetPane(path: string) {
  for (const key of Object.keys(sessionStorage))
    if (key.startsWith(LAST) && sessionStorage.getItem(key) === path) sessionStorage.removeItem(key);
}

const firsts = new Map<string, string>();
const listeners = new Set<() => void>();

function tell() {
  for (const f of listeners) f();
}

export function useOfferFirst(home: string, path: string | undefined) {
  useEffect(() => {
    if (!path) return;
    firsts.set(home, path);
    tell();
    return () => {
      firsts.delete(home);
      tell();
    };
  }, [home, path]);
}

export function useFirst(home: string | undefined): string | undefined {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => firsts.get(home ?? ""),
  );
}
