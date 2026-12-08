import { useSyncExternalStore } from "react";
import { toast } from "../../lib/toast.ts";

const UNDO_MS = 4000;

export const held = new Map<string, ReturnType<typeof setTimeout>>();

const heldListeners = new Set<() => void>();

let heldVersion = 0;

const bump = () => {
  heldVersion++;
  for (const f of heldListeners) f();
};

export function useHeld() {
  useSyncExternalStore(
    (f) => (heldListeners.add(f), () => heldListeners.delete(f)),
    () => heldVersion,
  );
  return held;
}

export type Resolve = (id: string) => Promise<unknown>;

export function approveWithUndo(ids: string[], send: Resolve, label = "Approved") {
  for (const id of ids) {
    held.set(
      id,
      setTimeout(() => {
        held.delete(id);
        bump();
        void send(id).catch((e: Error) => toast(e.message));
      }, UNDO_MS),
    );
  }
  bump();
  toast(label, "Undo", () => {
    for (const id of ids) {
      clearTimeout(held.get(id));
      held.delete(id);
    }
    bump();
  });
}
