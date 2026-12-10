import type { Client, MarksVm } from "@app/client";
import { useSyncExternalStore } from "react";
import { toast } from "../../lib/toast.ts";

/** A message you can act on: its stream and id, its words, whether you wrote it, and who wrote it. */
export interface MessageRef {
  stream: string;
  id: string;
  text: string;
  mine: boolean;
  author: string;
  project: string;
}

interface State {
  replying: MessageRef | null;
  editing: MessageRef | null;
  forwarding: MessageRef | null;
  /** Deleted on this screen, in their five seconds of Undo. */
  deleting: ReadonlySet<string>;
  /** Deleted for good: hidden until the server's copy says so too. */
  deleted: ReadonlySet<string>;
  /** Goes up each time Reply or Edit wants the input box focused. */
  focus: number;
}

let state: State = {
  replying: null,
  editing: null,
  forwarding: null,
  deleting: new Set(),
  deleted: new Set(),
  focus: 0,
};
const listeners = new Set<() => void>();
const timers = new Map<string, ReturnType<typeof setTimeout>>();

function set(next: Partial<State>) {
  state = { ...state, ...next };
  for (const f of listeners) f();
}

export function useActions(): State {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => state,
  );
}

/** Five seconds of Undo; end-to-end tests stretch it (localStorage e2eUndoSeconds), as the iPhone's do. */
export function undoSeconds(): number {
  try {
    return Number(localStorage.getItem("e2eUndoSeconds")) || 5;
  } catch {
    return 5;
  }
}

export const actions = {
  reply(m: MessageRef) {
    set({ replying: m, editing: null, focus: state.focus + 1 });
  },
  edit(m: MessageRef) {
    set({ editing: m, replying: null, focus: state.focus + 1 });
  },
  forward(m: MessageRef | null) {
    set({ forwarding: m });
  },
  cancel() {
    set({ replying: null, editing: null });
  },
  react(c: Client, m: MessageRef, emoji: string, on: boolean) {
    void c
      .request("messageReact", { stream: m.stream, message: m.id, emoji, on })
      .catch((e: Error) => toast(e.message));
  },
  /** Hides the message at once and sends the delete after five seconds, unless Undo comes first. */
  remove(c: Client, m: MessageRef) {
    const next: Partial<State> = { deleting: new Set(state.deleting).add(m.id) };
    if (state.editing?.id === m.id) next.editing = null;
    if (state.replying?.id === m.id) next.replying = null;
    set(next);
    clearTimeout(timers.get(m.id));
    timers.set(
      m.id,
      setTimeout(() => {
        timers.delete(m.id);
        void c
          .request("messageDelete", { stream: m.stream, message: m.id })
          .then(() => set({ deleted: new Set(state.deleted).add(m.id) }))
          .catch((e: Error) => toast(e.message))
          .finally(() => {
            const d = new Set(state.deleting);
            d.delete(m.id);
            set({ deleting: d });
          });
      }, undoSeconds() * 1000),
    );
  },
  undo(id: string) {
    clearTimeout(timers.get(id));
    timers.delete(id);
    const d = new Set(state.deleting);
    d.delete(id);
    set({ deleting: d });
  },
  /** Saves an edit; the same words change nothing. */
  async save(c: Client, text: string) {
    const m = state.editing;
    set({ editing: null });
    if (!m || text === m.text) return;
    await c.request("messageEdit", { stream: m.stream, message: m.id, text });
  },
  async send(c: Client, m: MessageRef, thread: string) {
    set({ forwarding: null });
    await c
      .request("messageForward", { stream: m.stream, message: m.id, thread, new: !thread })
      .then(() => toast(thread ? "Forwarded" : "Forwarded to a new thread"))
      .catch((e: Error) => toast(e.message));
  },
};

export const given = (marks: MarksVm | undefined, emoji: string) =>
  !!marks?.reactions.some((r) => r.emoji === emoji && r.by === "human");

/** The reactions in their fixed order, each with how many gave it and whether you did. */
export function chips(marks: MarksVm | undefined, order: readonly string[]) {
  if (!marks?.reactions.length) return [];
  return order.flatMap((emoji) => {
    const n = marks.reactions.filter((r) => r.emoji === emoji).length;
    return n ? [{ emoji, count: n, mine: given(marks, emoji) }] : [];
  });
}

/** A message's first line without its Markdown marks: the reply card's words. */
export function firstLine(text: string): string {
  const line = text.split("\n").find((l) => l.trim()) ?? "";
  return line
    .replaceAll(/\[([^\]\n]*)\]\([^)\s]*\)/g, "$1")
    .replaceAll(/[*_`#>]+/g, "")
    .trim();
}
