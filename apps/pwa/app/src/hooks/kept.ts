import type { Client } from "@app/client";
import { useEffect } from "react";
import { type Store, store, useStore } from "../lib/store.ts";
import { useClient } from "./useClient.ts";

interface Entry<T> {
  now: Store<T | undefined>;
  sent: Promise<unknown>;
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
    const e = all.get(c) ?? { now: store<T | undefined>(undefined), sent: Promise.resolve() };
    all.set(c, e);
    return e;
  };
  const put = (c: Client, now: T) => entryOf(c).now.set(now);
  const read = async (c: Client) => {
    const now = await load(c);
    put(c, now);
    return now;
  };
  const again = (c: Client) => {
    const { now } = entryOf(c);
    const shown = now.get();
    load(c).then(
      (fresh) => now.get() === shown && now.set(fresh),
      () => {},
    );
  };
  return {
    now: (c) => entryOf(c).now.get(),
    put,
    read,
    async change(c, next, send) {
      const e = entryOf(c);
      const before = e.now.get();
      e.now.set(next);
      const sent = e.sent.then(send);
      e.sent = sent.catch(() => {});
      try {
        await sent;
      } catch (err) {
        if (e.now.get() === next) {
          if (before !== undefined) e.now.set(before);
          again(c);
        }
        throw err;
      }
      if (e.now.get() === next) again(c);
    },
    useNow() {
      const c = useClient();
      const now = useStore(entryOf(c).now);
      useEffect(() => void read(c).catch((err: Error) => console.warn(err.message)), [c]);
      return now;
    },
  };
}
