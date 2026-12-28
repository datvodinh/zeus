import { useMemo, useSyncExternalStore } from "react";
import { mapStore, put } from "../../lib/store.ts";

export interface Opened {
  has: (id: string) => boolean;
  toggle: (id: string) => void;
}

/** A feed is built again whenever you come back to it. What you opened in it is kept here, for the visit. */
const feeds = mapStore<ReadonlySet<string>>();
const none: ReadonlySet<string> = new Set();

const openIn = (stream: string) => feeds.get().get(stream) ?? none;

export function useOpened(stream: string): Opened {
  const open = useSyncExternalStore(feeds.listen, () => openIn(stream));
  return useMemo(
    () => ({
      has: (id) => open.has(id),
      toggle: (id) => {
        const next = new Set(openIn(stream));
        if (!next.delete(id)) next.add(id);
        put(feeds, stream, next);
      },
    }),
    [open, stream],
  );
}
