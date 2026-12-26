import { useSyncExternalStore } from "react";

export interface Store<T> {
  get: () => T;
  set: (next: T) => void;
  listen: (f: () => void) => () => void;
}

export function store<T>(first: T): Store<T> {
  let now = first;
  const listeners = new Set<() => void>();
  return {
    get: () => now,
    set(next) {
      now = next;
      for (const f of listeners) f();
    },
    listen(f) {
      listeners.add(f);
      return () => listeners.delete(f);
    },
  };
}

export const useStore = <T>(s: Store<T>): T => useSyncExternalStore(s.listen, s.get);

export const mapStore = <T>() => store<ReadonlyMap<string, T>>(new Map());

export function put<T>(s: Store<ReadonlyMap<string, T>>, key: string, value: T | undefined) {
  const next = new Map(s.get());
  if (value === undefined) next.delete(key);
  else next.set(key, value);
  s.set(next);
}
