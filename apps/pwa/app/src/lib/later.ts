import { useSyncExternalStore } from "react";
import { toast } from "./toast.ts";

interface Entry {
  words: string;
  sent: boolean;
  timer?: ReturnType<typeof setTimeout>;
  go: () => void;
}

const LINGERS = 10_000;

const entries = new Map<string, Entry>();
const listeners = new Set<() => void>();
let version = 0;

const bump = () => {
  version++;
  for (const f of listeners) f();
};

const isOut = (id: string) => entries.has(id);

const listen = (f: () => void) => {
  listeners.add(f);
  return () => listeners.delete(f);
};

export function undoSeconds(): number {
  try {
    return Number(localStorage.getItem("e2eUndoSeconds")) || 5;
  } catch {
    return 5;
  }
}

export function useLater(): (id: string) => boolean {
  useSyncExternalStore(listen, () => version);
  return isOut;
}

export function useStage(id: string): "" | "waits" | "sent" {
  return useSyncExternalStore(listen, () => {
    const e = entries.get(id);
    return e ? (e.sent ? "sent" : "waits") : "";
  });
}

export function undo(id: string) {
  const e = entries.get(id);
  if (!e || e.sent) return;
  clearTimeout(e.timer);
  entries.delete(id);
  bump();
}

export function later(id: string, words: string, send: () => Promise<unknown>, onUndo?: () => void) {
  clearTimeout(entries.get(id)?.timer);
  const drop = () => {
    if (entries.get(id) !== entry) return;
    entries.delete(id);
    bump();
  };
  const entry: Entry = {
    words,
    sent: false,
    go: () => {
      clearTimeout(entry.timer);
      entry.sent = true;
      bump();
      send().then(
        () => {
          entry.timer = setTimeout(drop, LINGERS);
          return entry;
        },
        (e: Error) => {
          drop();
          toast(e.message);
        },
      );
    },
  };
  entry.timer = setTimeout(entry.go, undoSeconds() * 1000);
  entries.set(id, entry);
  bump();
  if (!words) return;
  const same = [...entries].flatMap(([x, e]) => (!e.sent && e.words === words ? [x] : []));
  toast(same.length > 1 ? `${same.length} ${words.toLowerCase()}` : words, "Undo", () => {
    for (const x of same) undo(x);
    onUndo?.();
  });
}

export function clearLater() {
  for (const e of entries.values()) clearTimeout(e.timer);
  entries.clear();
  bump();
}

window.addEventListener("pagehide", () => {
  for (const e of entries.values()) if (!e.sent) e.go();
});
