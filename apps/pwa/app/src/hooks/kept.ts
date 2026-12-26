import type { Client } from "@app/client";
import { useEffect } from "react";
import { type Store, store, useStore } from "../lib/store.ts";
import { useClient } from "./useClient.ts";

interface Entry<T> {
  now: Store<T | undefined>;
  sent: Promise<unknown>;
  changes: number;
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
    const e = all.get(c) ?? { now: store<T | undefined>(undefined), sent: Promise.resolve(), changes: 0 };
    all.set(c, e);
    return e;
  };
  const put = (c: Client, now: T) => {
    const e = entryOf(c);
    e.changes += 1;
    e.now.set(now);
  };
  const read = async (c: Client) => {
    const e = entryOf(c);
    const asked = e.changes;
    const now = await load(c);
    if (e.changes === asked) e.now.set(now);
    return now;
  };
  return {
    now: (c) => entryOf(c).now.get(),
    put,
    read,
    async change(c, next, send) {
      const e = entryOf(c);
      const before = e.now.get();
      put(c, next);
      const mine = e.changes;
      const settle = (now: T) => {
        if (e.changes !== mine) return;
        put(c, now);
        read(c).catch(() => {});
      };
      const sent = e.sent.then(send);
      e.sent = sent.catch(() => {});
      try {
        await sent;
      } catch (err) {
        settle(before ?? next);
        throw err;
      }
      settle(next);
    },
    useNow() {
      const c = useClient();
      const now = useStore(entryOf(c).now);
      useEffect(() => void read(c).catch((err: Error) => console.warn(err.message)), [c]);
      return now;
    },
  };
}
