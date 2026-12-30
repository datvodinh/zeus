import type { Client } from "@app/client";
import { createContext, useCallback, useContext, useEffect, useState, useSyncExternalStore } from "react";
import { useStill } from "../lib/store.ts";

// App plumbing: the client context, a small history router, view hooks and formatting.
export const ClientContext = createContext<Client | null>(null);

export function useClient(): Client {
  const c = useContext(ClientContext);
  if (!c) throw new Error("no client");
  return c;
}

/** Re-renders when any of the streams changes; returns the view built by `read`. */
export function useView<T>(streams: string[], read: (c: Client) => T): T {
  const c = useClient();
  const key = streams.join("|");
  // oxlint-disable-next-line react-hooks/exhaustive-deps -- key stands for streams
  useEffect(() => c.watch(streams), [c, key]);
  const subscribe = useCallback(
    (changed: () => void) => {
      const set = new Set(key.split("|"));
      let raf = 0;
      const off = c.onChange((s) => {
        if (!set.has(s) || raf) return;
        // Coalesce bursts (replays, token streams) into one render per frame.
        raf = requestAnimationFrame(() => {
          raf = 0;
          changed();
        });
      });
      return () => {
        off();
        if (raf) cancelAnimationFrame(raf);
      };
    },
    [c, key],
  );
  useSyncExternalStore(subscribe, () => streams.reduce((n, s) => n + c.rev(s), 0));
  return useStill(read(c));
}

const answers = new WeakMap<Client, Map<string, unknown>>();

function answersOf(c: Client): Map<string, unknown> {
  const all = answers.get(c) ?? new Map<string, unknown>();
  answers.set(c, all);
  return all;
}

export interface Loaded<T> {
  data: T | undefined;
  loaded: boolean;
  error: string;
  reload: () => void;
}

/** Loads a request result and reloads it when `deps` change or reload() is called, which forgets the error of before.
 * With `keep`, a page opened again starts with the last answer kept under that name. */
export function useLoad<T>(load: (c: Client) => Promise<T>, deps: unknown[], keep = ""): Loaded<T> {
  const c = useClient();
  const [data, setData] = useState(() => (keep ? (answersOf(c).get(keep) as T | undefined) : undefined));
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => {
    let live = true;
    load(c)
      .then((d) => {
        if (keep) answersOf(c).set(keep, d);
        if (!live) return;
        setData(d);
        setLoaded(true);
        setError("");
      })
      .catch((e: Error) => live && setError(e.message));
    return () => {
      live = false;
    };
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- the caller passes deps
  }, [c, n, ...deps]);
  const reload = useCallback(() => {
    setError("");
    setN((x) => x + 1);
  }, []);
  return useStill({ data, loaded, error, reload });
}

export function useConnection() {
  const c = useClient();
  return useSyncExternalStore(
    (f) => c.onConnection(f),
    () => c.connection,
  );
}
