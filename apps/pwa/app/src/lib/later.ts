import type { Look } from "@app/ui";
import { mapStore, put, useStore } from "./store.ts";
import { toast } from "./toast.ts";

interface Entry {
  words: string;
  sent: boolean;
  timer?: ReturnType<typeof setTimeout>;
  go: () => void;
}

const LINGERS = 10_000;

const entries = mapStore<Entry>();

function undoSeconds(): number {
  try {
    return Number(localStorage.getItem("e2eUndoSeconds")) || 5;
  } catch {
    return 5;
  }
}

export const useLater = (): ReadonlyMap<string, { sent: boolean }> => useStore(entries);

export function useStage(id: string): "" | "waits" | "sent" {
  const e = useLater().get(id);
  return e ? (e.sent ? "sent" : "waits") : "";
}

export function undo(id: string) {
  const e = entries.get().get(id);
  if (!e || e.sent) return;
  clearTimeout(e.timer);
  put(entries, id, undefined);
}

/** Shows an item again, whether its delete was sent or still waits. */
export function keep(id: string) {
  clearTimeout(entries.get().get(id)?.timer);
  put(entries, id, undefined);
}

/** `look` is the face of what it was done to. Several of a kind are counted, and have none. */
export function later(
  id: string,
  words: string,
  send: () => Promise<unknown>,
  onUndo?: () => void,
  look?: Look,
) {
  clearTimeout(entries.get().get(id)?.timer);
  const drop = () => {
    if (entries.get().get(id) === entry) put(entries, id, undefined);
  };
  const entry: Entry = {
    words,
    sent: false,
    go: () => {
      clearTimeout(entry.timer);
      entry.sent = true;
      put(entries, id, entry);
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
  put(entries, id, entry);
  if (!words) return;
  const same = [...entries.get()].flatMap(([x, e]) => (!e.sent && e.words === words ? [x] : []));
  const several = same.length > 1;
  const back = () => {
    for (const x of same) undo(x);
    onUndo?.();
  };
  toast(several ? `${same.length} ${words.toLowerCase()}` : words, "Undo", back, several ? undefined : look);
}

export function clearLater() {
  for (const e of entries.get().values()) clearTimeout(e.timer);
  entries.set(new Map());
}

window.addEventListener("pagehide", () => {
  for (const e of entries.get().values()) if (!e.sent) e.go();
});
