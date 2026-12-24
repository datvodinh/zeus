import { type AnswerVm, type Client, type QuestionVm, stepped, stepUp } from "@app/client";
import { useMemo } from "react";
import { later, undo, useLater } from "../../lib/later.ts";
import { ALWAYS_ALLOW, type From, isMachineAsk } from "./answers.ts";

export interface Held {
  answers: AnswerVm[];
  sent: boolean;
}

const given = new Map<string, AnswerVm[]>();

const laterId = (question: string) => `answer:${question}`;

export function useHeld(): ReadonlyMap<string, Held> {
  const out = useLater();
  return useMemo(() => {
    const held = new Map<string, Held>();
    for (const [id, answers] of given) {
      const it = out.get(laterId(id));
      if (it) held.set(id, { answers, sent: it.sent });
    }
    return held;
  }, [out]);
}

const always = (q: QuestionVm, answers: AnswerVm[]) =>
  isMachineAsk(q) && answers.some((a) => a.chosen[0] === ALWAYS_ALLOW);

export async function answer(
  c: Client,
  q: QuestionVm,
  answers: AnswerVm[],
  from: From,
  passkey: boolean,
): Promise<boolean> {
  const forGood = always(q, answers);
  if (passkey && forGood) {
    try {
      await stepUp();
    } catch {
      return false;
    }
  }
  const send = () => c.request("questionAnswer", { id: q.id, answers, from });
  given.set(q.id, answers);
  later(laterId(q.id), "", () => (forGood ? stepped(send) : send()));
  return true;
}

export const undoAnswer = (question: string) => undo(laterId(question));
