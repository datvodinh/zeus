import { useEffect } from "react";
import { mapStore, put, useStore } from "../store.ts";

const LAST = "pane:last:";
export const lastKey = (home: string) => `${LAST}${home}`;

export function forgetPane(path: string) {
  for (const key of Object.keys(sessionStorage))
    if (key.startsWith(LAST) && sessionStorage.getItem(key) === path) sessionStorage.removeItem(key);
}

const firsts = mapStore<string>();

export function useOfferFirst(home: string, path: string | undefined) {
  useEffect(() => {
    if (!path) return;
    put(firsts, home, path);
    return () => put(firsts, home, undefined);
  }, [home, path]);
}

export const useFirst = (home: string | undefined): string | undefined => useStore(firsts).get(home ?? "");
