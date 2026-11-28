// Questions (contract 16): what an agent, the coordinator or policy needs you to answer. The same panel shows in the
// chat, the thread and the Inbox; the first answer from any of them wins.
import type { AnswerVm, QuestionVm } from "@app/client";
import { stepUp } from "@app/client";
import { Icon } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { useClient } from "../hooks/useClient.ts";
import { toast } from "../lib/toast.ts";

const UNDO_MS = 5000;

export function QuestionPanel({ q, from }: { q: QuestionVm; from: "chat" | "inbox" | "thread" }) {
  const c = useClient();
  const [step, setStep] = useState(0);
  const [picked, setPicked] = useState<AnswerVm[]>(() => q.items.map(() => ({ chosen: [], text: "" })));
  const [writing, setWriting] = useState(false);
  const [held, setHeld] = useState<AnswerVm[] | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const answered = q.state === "answered";
  const closed = q.state === "closed";
  useEffect(() => {
    if (!answered && !closed) return;
    clearTimeout(timer.current);
    setHeld(null);
  }, [answered, closed]);
  const shown = answered ? q.answers : (held ?? picked);
  const item = q.items[Math.min(step, q.items.length - 1)];
  const confirm = q.from === "policy";
  const prod = confirm && q.env === "prod";

  const send = async (answers: AnswerVm[]) => {
    try {
      if (prod) await stepUp();
      await c.request("questionAnswer", { id: q.id, answers, from });
    } catch (e) {
      setHeld(null);
      toast((e as Error).message);
    }
  };
  const finish = (answers: AnswerVm[]) => {
    setHeld(answers);
    setWriting(false);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void send(answers), UNDO_MS);
  };
  const undo = () => {
    clearTimeout(timer.current);
    setHeld(null);
    setStep(0);
    setPicked(q.items.map(() => ({ chosen: [], text: "" })));
  };
  const choose = (i: number) => {
    if (answered || closed || held) return;
    const next = picked.map((a, k) => {
      if (k !== step) return a;
      if (!item?.multi) return { chosen: [i], text: "" };
      return { ...a, chosen: a.chosen.includes(i) ? a.chosen.filter((x) => x !== i) : [...a.chosen, i] };
    });
    setPicked(next);
    if (item?.multi) return;
    if (step + 1 < q.items.length) setStep(step + 1);
    else finish(next);
  };
  const ownWords = (text: string) => {
    const next = picked.map((a, k) => (k === step ? { chosen: a.chosen, text } : a));
    setPicked(next);
    if (step + 1 < q.items.length) {
      setStep(step + 1);
      setWriting(false);
    } else finish(next);
  };

  const folded = (answered || held) && q.items.length > 1;
  return (
    <div
      className="qpanel"
      data-testid="question"
      data-state={answered || closed ? q.state : held ? "held" : "open"}
    >
      {(q.threadTitle || q.from === "coordinator") && from !== "thread" && (
        <div className="qwho">
          <span className="qmark" />
          <b>{q.from === "coordinator" ? "Coordinator" : q.threadTitle}</b>
          {q.items.length > 1 && !folded && (
            <span className="qstep">
              {step + 1} of {q.items.length}
            </span>
          )}
        </div>
      )}
      {folded ? (
        <div className="qrows">
          {q.items.map((it, k) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: items are positional
            <div className="qsum" key={k} data-testid="question-summary">
              <span>{it.header || it.prompt}</span>
              <b>
                {answerWords(
                  it.options.map((o) => o.label),
                  shown[k],
                )}
              </b>
            </div>
          ))}
        </div>
      ) : (
        item && (
          <>
            <div className="qprompt">{item.prompt}</div>
            {confirm && q.detail && <div className="qdetail mono">{q.detail}</div>}
            <div className="qopts">
              {item.options.map((o, i) => {
                const on = shown[step]?.chosen.includes(i) ?? false;
                const dim = (answered || held) && !on;
                return (
                  <button
                    type="button"
                    // biome-ignore lint/suspicious/noArrayIndexKey: options are positional
                    key={i}
                    className={`qopt${on ? " on" : ""}${item.recommended === i && !answered && !held ? " rec" : ""}`}
                    style={dim ? { opacity: 0.4 } : undefined}
                    disabled={answered || closed || !!held}
                    aria-pressed={on}
                    onClick={() => choose(i)}
                    data-testid="question-option"
                  >
                    <span className="tx">
                      <b>{o.label}</b>
                      {o.detail && <small>{o.detail}</small>}
                    </span>
                    {on ? (
                      <Icon name="check" size="xs" />
                    ) : (
                      item.recommended === i &&
                      !answered &&
                      !held && <span className="qrec">Recommended</span>
                    )}
                  </button>
                );
              })}
            </div>
            {item.multi && !answered && !held && (
              <button
                type="button"
                className="chip pri"
                disabled={!picked[step]?.chosen.length}
                onClick={() => (step + 1 < q.items.length ? setStep(step + 1) : finish(picked))}
              >
                {step + 1 < q.items.length ? "Next" : "Done"}
              </button>
            )}
          </>
        )
      )}
      <div className="qlast">
        {answered || held ? (
          <>
            <span className="qdone" data-testid="question-answered">
              <Icon name="check" size="xs" /> Answered
              {answered && q.answeredFrom && from !== q.answeredFrom ? ` in the ${q.answeredFrom}` : ""}
            </span>
            {held && (
              <button type="button" className="chip" onClick={undo} data-testid="question-undo">
                Undo
              </button>
            )}
          </>
        ) : closed ? (
          <span className="qdone">Closed</span>
        ) : writing ? (
          <OwnWords onSend={ownWords} onCancel={() => setWriting(false)} />
        ) : (
          q.allowText && (
            <button
              type="button"
              className="qwrite"
              onClick={() => setWriting(true)}
              data-testid="question-own-words"
            >
              <Icon name="chat" size="xs" /> Answer in your own words
            </button>
          )
        )}
      </div>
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
      {/* biome-ignore lint/a11y/noAutofocus: the field opens on request */}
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

function answerWords(labels: string[], a: AnswerVm | undefined): string {
  if (!a) return "";
  const words = a.chosen.map((i) => labels[i] ?? "").filter(Boolean);
  if (a.text) words.push(a.text);
  return words.join(", ");
}
