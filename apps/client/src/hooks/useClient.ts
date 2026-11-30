import type { Client } from "@app/client";
import { createContext, useCallback, useContext, useEffect, useState, useSyncExternalStore } from "react";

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
  const [, bump] = useState(0);
  useEffect(() => {
    const set = new Set(streams);
    let raf = 0;
    const off = c.onChange((s) => {
      if (!set.has(s) || raf) return;
      // Coalesce bursts (replays, token streams) into one render per frame.
      raf = requestAnimationFrame(() => {
        raf = 0;
        bump((n) => n + 1);
      });
    });
    return () => {
      off();
      if (raf) cancelAnimationFrame(raf);
    };
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- key stands for streams
  }, [c, key]);
  return read(c);
}

/** Loads a request result and reloads it when `deps` change or reload() is called. */
export function useLoad<T>(
  load: (c: Client) => Promise<T>,
  deps: unknown[],
): { data: T | undefined; error: string; reload: () => void } {
  const c = useClient();
  const [data, setData] = useState<T>();
  const [error, setError] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => {
    let live = true;
    load(c)
      .then((d) => live && (setData(d), setError("")))
      .catch((e: Error) => live && setError(e.message));
    return () => {
      live = false;
    };
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- the caller passes deps
  }, [c, n, ...deps]);
  return { data, error, reload: useCallback(() => setN((x) => x + 1), []) };
}

export function useConnection() {
  const c = useClient();
  return useSyncExternalStore(
    (f) => c.onConnection(f),
    () => c.connection,
  );
}
