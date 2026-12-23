import { type AnswerVm, type Client, type QuestionVm, stepped, stepUp } from "@app/client";
import { useSyncExternalStore } from "react";
import { undoSeconds } from "../../lib/later.ts";
import { toast } from "../../lib/toast.ts";
import { ALWAYS_ALLOW, type From, isMachineAsk } from "./answers.ts";

export interface Held {
  answers: AnswerVm[];
  sent: boolean;
}

const LINGERS = 10_000;

let held: ReadonlyMap<string, Held> = new Map();
const listeners = new Set<() => void>();
const waits = new Map<string, { timer: ReturnType<typeof setTimeout>; send: () => void }>();

function put(id: string, h: Held | undefined) {
  const next = new Map(held);
  if (h) next.set(id, h);
  else next.delete(id);
  held = next;
  for (const f of listeners) f();
}

function stop(id: string) {
  clearTimeout(waits.get(id)?.timer);
  waits.delete(id);
}

export function useHeld(): ReadonlyMap<string, Held> {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => held,
  );
}

const always = (q: QuestionVm, answers: AnswerVm[]) =>
  isMachineAsk(q) && answers.some((a) => a.chosen[0] === ALWAYS_ALLOW);

async function send(c: Client, q: QuestionVm, answers: AnswerVm[], from: From) {
  stop(q.id);
  put(q.id, { answers, sent: true });
  const call = () => c.request("questionAnswer", { id: q.id, answers, from });
  try {
    await (always(q, answers) ? stepped(call) : call());
    setTimeout(() => put(q.id, undefined), LINGERS);
  } catch (e) {
    put(q.id, undefined);
    toast((e as Error).message);
  }
}

export async function answer(
  c: Client,
  q: QuestionVm,
  answers: AnswerVm[],
  from: From,
  passkey: boolean,
): Promise<boolean> {
  if (passkey && always(q, answers)) {
    try {
      await stepUp();
    } catch {
      return false;
    }
  }
  stop(q.id);
  put(q.id, { answers, sent: false });
  const go = () => void send(c, q, answers, from);
  waits.set(q.id, { timer: setTimeout(go, undoSeconds() * 1000), send: go });
  return true;
}

export function undoAnswer(id: string) {
  stop(id);
  put(id, undefined);
}

window.addEventListener("pagehide", () => {
  for (const w of waits.values()) w.send();
});
