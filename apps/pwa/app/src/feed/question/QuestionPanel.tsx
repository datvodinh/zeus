// Questions (contract 16, design system 71): what an agent, the coordinator or policy needs you to answer. The same
// panel shows in the chat, the thread and the Inbox; the first answer from any of them wins. Once answered the card
// folds to the question in small and the answer; a tap shows the options again, read only.
import { type AnswerVm, type QuestionVm, stepped, stepUp } from "@app/client";
import { Icon } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useWide } from "../../hooks/useWide.ts";
import { toast } from "../../lib/toast.ts";
import { ALWAYS_ALLOW, isMachineAsk } from "./answers.ts";
import { MachineHead } from "./MachineHead.tsx";
import { QuestionFold } from "./QuestionFold.tsx";

const UNDO_MS = 5000;

const blank = (q: QuestionVm): AnswerVm[] => q.items.map(() => ({ chosen: [], text: "" }));

export function QuestionPanel({
  q,
  from,
  variant = "card",
}: {
  q: QuestionVm;
  from: "chat" | "inbox" | "thread";
  variant?: "card" | "page";
}) {
  const c = useClient();
  const desk = useWide();
  // An owner with no passkey passes step-up, so only a person with one is asked for it.
  const passkey = (useAuth().auth.passkeys ?? 0) > 0;
  const [step, setStep] = useState(0);
  const [picked, setPicked] = useState<AnswerVm[]>(() => blank(q));
  const [writing, setWriting] = useState(false);
  const [held, setHeld] = useState<AnswerVm[] | null>(null);
  const [peek, setPeek] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const answered = q.state === "answered";
  const closed = q.state === "closed";
  useEffect(() => {
    if (!answered && !closed) return;
    clearTimeout(timer.current);
    setHeld(null);
  }, [answered, closed]);
  const settled = answered || closed || !!held;
  const shown = answered ? q.answers : (held ?? picked);
  const machine = isMachineAsk(q);
  const confirm = q.from === "policy" && !machine;
  const always = (answers: AnswerVm[]) => machine && answers.some((a) => a.chosen[0] === ALWAYS_ALLOW);

  const send = async (answers: AnswerVm[]) => {
    const call = () => c.request("questionAnswer", { id: q.id, answers, from });
    try {
      await (always(answers) ? stepped(call) : call());
    } catch (e) {
      setHeld(null);
      toast((e as Error).message);
    }
  };
  const reset = () => {
    setStep(0);
    setPicked(blank(q));
  };
  const finish = async (answers: AnswerVm[]) => {
    setWriting(false);
    if (always(answers) && passkey) {
      // Always Allow is confirmed before it folds: a closed passkey prompt leaves the question as it was.
      try {
        await stepUp();
      } catch {
        reset();
        return;
      }
    }
    setHeld(answers);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void send(answers), UNDO_MS);
  };
  const undo = () => {
    clearTimeout(timer.current);
    setHeld(null);
    reset();
  };
  const next = (answers: AnswerVm[]) => {
    if (step + 1 < q.items.length) setStep(step + 1);
    else void finish(answers);
  };
  const choose = (i: number) => {
    if (settled) return;
    const multi = q.items[step]?.multi;
    const answers = picked.map((a, k) => {
      if (k !== step) return a;
      if (!multi) return { chosen: [i], text: "" };
      return { ...a, chosen: a.chosen.includes(i) ? a.chosen.filter((x) => x !== i) : [...a.chosen, i] };
    });
    setPicked(answers);
    if (!multi) next(answers);
  };
  const ownWords = (text: string) => {
    const answers = picked.map((a, k) => (k === step ? { chosen: a.chosen, text } : a));
    setPicked(answers);
    if (step + 1 < q.items.length) setWriting(false);
    next(answers);
  };

  const item = (k: number) => {
    const it = q.items[k];
    if (!it) return null;
    return (
      <div className="qitem" key={k}>
        {machine && q.machines[k] && <MachineHead m={q.machines[k]} />}
        {(variant === "card" || q.items.length > 1) && <div className="qprompt">{it.prompt}</div>}
        {confirm && q.detail && <div className="qdetail mono">{q.detail}</div>}
        <div className="qopts">
          {it.options.map((o, i) => {
            const on = shown[k]?.chosen.includes(i) ?? false;
            const rec = it.recommended === i && !settled && !confirm && !machine;
            return (
              <button
                type="button"
                key={i}
                className={`qopt${on ? " on" : ""}${rec ? " rec" : ""}`}
                disabled={settled}
                aria-pressed={on}
                onClick={() => choose(i)}
                data-testid="question-option"
              >
                <span className="tx">
                  <b>{o.label}</b>
                  {o.detail && <small>{o.detail}</small>}
                </span>
                {on ? <Icon name="check" size="xs" /> : rec && <span className="qrec">Recommended</span>}
              </button>
            );
          })}
        </div>
      </div>
    );
  };

  const cls = `qpanel${variant === "page" ? " page" : ""}${desk ? " qdesk" : ""}${settled && !peek ? " fold" : ""}`;
  return (
    <div
      className={cls}
      data-testid="question"
      data-state={answered || closed ? q.state : held ? "held" : "open"}
    >
      {settled ? (
        peek ? (
          <div className="qpeek">
            <button
              type="button"
              className="qtail up"
              aria-label="Hide the options"
              aria-expanded="true"
              onClick={() => setPeek(false)}
              data-testid="question-fold"
            >
              <Icon name="chevD" size="xs" />
            </button>
            {q.items.map((_, k) => item(k))}
          </div>
        ) : (
          <QuestionFold
            q={q}
            from={from}
            shown={shown}
            onUndo={held ? undo : undefined}
            onOpen={() => setPeek(true)}
          />
        )
      ) : (
        <>
          {q.items.length > 1 && (
            <span className="qstep">
              {step + 1} of {q.items.length}
            </span>
          )}
          {item(Math.min(step, q.items.length - 1))}
          {q.items[step]?.multi && (
            <button
              type="button"
              className="chip pri"
              disabled={!picked[step]?.chosen.length}
              onClick={() => next(picked)}
            >
              {step + 1 < q.items.length ? "Next" : "Done"}
            </button>
          )}
          {writing ? (
            <div className="qlast">
              <OwnWords onSend={ownWords} onCancel={() => setWriting(false)} />
            </div>
          ) : (
            q.allowText && (
              <div className="qlast">
                <button
                  type="button"
                  className="qwrite"
                  onClick={() => setWriting(true)}
                  data-testid="question-own-words"
                >
                  <Icon name="chat" size="xs" /> Answer in your own words
                </button>
              </div>
            )
          )}
        </>
      )}
    </div>
  );
}

function OwnWords({ onSend, onCancel }: { onSend: (text: string) => void; onCancel: () => void }) {
  const [text, setText] = useState("");
  return (
    <form
      className="qown"
      onSubmit={(e) => {
        e.preventDefault();
        if (text.trim()) onSend(text.trim());
      }}
    >
      <input
        autoFocus
        value={text}
        onChange={(e) => setText(e.target.value)}
        aria-label="Your answer"
        data-testid="question-text"
      />
      <button type="submit" className="chip pri" disabled={!text.trim()}>
        Send
      </button>
      <button type="button" className="chip" onClick={onCancel}>
        Cancel
      </button>
    </form>
  );
}
