import type { Client, MarksVm } from "@app/client";
import { later } from "../../lib/later.ts";
import { store, useStore } from "../../lib/store.ts";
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
  /** Goes up each time Reply or Edit wants the input box focused. */
  focus: number;
}

const state = store<State>({ replying: null, editing: null, forwarding: null, focus: 0 });

const set = (next: Partial<State>) => state.set({ ...state.get(), ...next });

export const useActions = (): State => useStore(state);

/** What a message's delete is called while it can still be taken back. */
export const removal = (message: string) => `message:${message}`;

export const actions = {
  reply(m: MessageRef) {
    set({ replying: m, editing: null, focus: state.get().focus + 1 });
  },
  edit(m: MessageRef) {
    set({ editing: m, replying: null, focus: state.get().focus + 1 });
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
  remove(c: Client, m: MessageRef) {
    const { replying, editing } = state.get();
    if (editing?.id === m.id || replying?.id === m.id) actions.cancel();
    later(removal(m.id), "", () => c.request("messageDelete", { stream: m.stream, message: m.id }));
  },
  /** Saves an edit; the same words change nothing. */
  async save(c: Client, text: string) {
    const m = state.get().editing;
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
