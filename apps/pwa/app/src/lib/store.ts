import { createContext, useContext, useRef, useSyncExternalStore } from "react";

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

/** A page on its way out. The object stays the same, so nothing in the page renders when `now` turns. */
export const StillContext = createContext({ now: false });

/** What a page on its way out shows stays as it was when you left, whatever happens to it since. */
export function useStill<T>(value: T): T {
  const still = useContext(StillContext);
  const last = useRef(value);
  // oxlint-disable-next-line react/refs -- an effect is too late: the page can lose what it shows in the render that leaves it
  if (!still.now) last.current = value;
  // oxlint-disable-next-line react/refs -- as above
  return last.current;
}

export const useStore = <T>(s: Store<T>): T => useStill(useSyncExternalStore(s.listen, s.get));

export const mapStore = <T>() => store<ReadonlyMap<string, T>>(new Map());

export function put<T>(s: Store<ReadonlyMap<string, T>>, key: string, value: T | undefined) {
  const next = new Map(s.get());
  if (value === undefined) next.delete(key);
  else next.set(key, value);
  s.set(next);
}
