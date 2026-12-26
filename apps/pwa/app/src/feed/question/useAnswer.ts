import type { AnswerVm, QuestionVm } from "@app/client";
import { useState } from "react";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient } from "../../hooks/useClient.ts";
import { blank, type From, pick } from "./answers.ts";
import { answer } from "./held.ts";

export function useAnswer(q: QuestionVm, from: From, onDone?: (answers: AnswerVm[]) => void) {
  const c = useClient();
  const passkey = (useAuth().auth.passkeys ?? 0) > 0;
  const [step, setStep] = useState(0);
  const [picked, setPicked] = useState(() => blank(q));
  const it = q.items[step];
  const next = async (answers: AnswerVm[]) => {
    if (step + 1 < q.items.length) return setStep(step + 1);
    if (await answer(c, q, answers, from, passkey)) return onDone?.(answers);
    setStep(0);
    setPicked(blank(q));
  };
  const choose = (i: number) => {
    const answers = pick(picked, step, i, !!it?.multi);
    setPicked(answers);
    if (!it?.multi) void next(answers);
  };
  const say = async (text: string) => {
    const answers = picked.map((a, k) => (k === step ? { ...a, text } : a));
    setPicked(answers);
    await next(answers);
  };
  return {
    step,
    it,
    chosen: picked[step]?.chosen ?? [],
    choose,
    say,
    next: () => void next(picked),
  };
}
