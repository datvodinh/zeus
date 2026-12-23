import type { Client } from "@app/client";
import { useCallback, useEffect, useSyncExternalStore } from "react";
import { useClient } from "./useClient.ts";

interface Entry<T> {
  now?: T;
  listeners: Set<() => void>;
}

export interface Kept<T> {
  useNow: () => T | undefined;
  now: (c: Client) => T | undefined;
  put: (c: Client, now: T) => void;
  read: (c: Client) => Promise<T>;
  change: (c: Client, next: T, send: () => Promise<unknown>) => Promise<void>;
}

export function kept<T>(load: (c: Client) => Promise<T>): Kept<T> {
  const all = new WeakMap<Client, Entry<T>>();
  const entryOf = (c: Client): Entry<T> => {
    const e = all.get(c) ?? { listeners: new Set() };
    all.set(c, e);
    return e;
  };
  const put = (c: Client, now: T) => {
    const e = entryOf(c);
    e.now = now;
    for (const f of e.listeners) f();
  };
  const read = async (c: Client) => {
    const now = await load(c);
    put(c, now);
    return now;
  };
  return {
    now: (c) => entryOf(c).now,
    put,
    read,
    async change(c, next, send) {
      const before = entryOf(c).now;
      put(c, next);
      try {
        await send();
      } catch (e) {
        if (before !== undefined) put(c, before);
        throw e;
      }
    },
    useNow() {
      const c = useClient();
      const e = entryOf(c);
      const now = useSyncExternalStore(
        useCallback(
          (f) => {
            e.listeners.add(f);
            return () => e.listeners.delete(f);
          },
          [e],
        ),
        () => e.now,
      );
      useEffect(() => void read(c).catch((err: Error) => console.warn(err.message)), [c]);
      return now;
    },
  };
}
