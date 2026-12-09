import { useSyncExternalStore } from "react";
import { hideToast, toast } from "../../lib/toast.ts";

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
  /** Deleted and still undoable: the row is out and the toast offers Undo. */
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

/** Takes the row out at once, says so in the toast with Undo, and sends the delete after five seconds; a refused delete
 * brings the row back. Several deletes in the window are counted, and Undo brings them all back. */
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
  const n = undoableIds().length;
  toast(n > 1 ? `${n} Deleted` : "Deleted", "Undo", () => {
    undoAll();
    hideToast();
  });
}

function undoableIds(): string[] {
  return [...entries].filter(([, e]) => !e.sent).map(([id]) => id);
}

export function undoAll() {
  for (const id of undoableIds()) undoDelete(id);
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
