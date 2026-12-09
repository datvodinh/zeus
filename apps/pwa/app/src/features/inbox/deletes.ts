import { useSyncExternalStore } from "react";

export const UNDO_MS = 5000;

type Entry = { timer?: ReturnType<typeof setTimeout>; sent: boolean };

const entries = new Map<string, Entry>();
const listeners = new Set<() => void>();
let version = 0;

const bump = () => {
  version++;
  for (const f of listeners) f();
};

export type Deletes = {
  /** Deleted and still undoable: the item reads "Deleted · Undo". */
  undoable: (id: string) => boolean;
  /** Sent: the item is gone from the list until the broker's event removes it, or comes back if refused. */
  gone: (id: string) => boolean;
};

export function useDeletes(): Deletes {
  useSyncExternalStore(
    (f) => (listeners.add(f), () => listeners.delete(f)),
    () => version,
  );
  return {
    undoable: (id) => entries.get(id)?.sent === false,
    gone: (id) => entries.get(id)?.sent === true,
  };
}

/** Folds the item at once and sends the delete after five seconds of Undo; a refused delete brings the item back. */
export function deleteWithUndo(id: string, send: () => Promise<unknown>) {
  clearTimeout(entries.get(id)?.timer);
  const entry: Entry = { sent: false };
  entry.timer = setTimeout(() => {
    entry.sent = true;
    entry.timer = undefined;
    bump();
    send().catch(() => {
      if (entries.get(id) === entry) entries.delete(id);
      bump();
    });
  }, UNDO_MS);
  entries.set(id, entry);
  bump();
}

export function undoDelete(id: string) {
  const e = entries.get(id);
  if (!e || e.sent) return;
  clearTimeout(e.timer);
  entries.delete(id);
  bump();
}

/** Forgets sent deletes whose items the broker has removed, so an id seen again starts fresh. */
export function forgetDeletes(live: Set<string>) {
  let changed = false;
  for (const [id, e] of entries)
    if (e.sent && !live.has(id)) {
      entries.delete(id);
      changed = true;
    }
  if (changed) bump();
}

export function clearDeletes() {
  for (const e of entries.values()) clearTimeout(e.timer);
  entries.clear();
  bump();
}
