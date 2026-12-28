import type { AnswerVm, QuestionVm, ThreadVm } from "@app/client";
import { cx, Icon, QuietLine, Unfold } from "@app/ui";
import { useEffect, useState } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { nice } from "../../lib/format.ts";
import { Speaker } from "../message/Speaker.tsx";
import { closedWords, type From, saidOf } from "./answers.ts";
import { undoAnswer, useHeld } from "./held.ts";

export function Answered({ q, from, thread }: { q: QuestionVm; from: From; thread?: ThreadVm }) {
  const held = useHeld().get(q.id);
  const late = q.state !== "open" && !!held && !held.sent;
  useEffect(() => {
    if (late) undoAnswer(q.id);
  }, [late, q.id]);
  if (q.state === "open" && !held) return null;
  const inThread = from === "thread";
  const speaker = !inThread && q.from !== "coordinator" && (
    <Speaker thread={q.thread} title={thread?.title || q.threadTitle || "Thread"} />
  );
  if (q.state === "closed")
    return (
      <div className="turn" data-testid="question" data-state="closed">
        <QuietLine text={<span data-testid="question-closed">{closedLine(q, from)}</span>} />
      </div>
    );
  const answers = q.state === "answered" ? q.answers : (held?.answers ?? []);
  const undo = q.state === "open" && held && !held.sent;
  return (
    <div className="turn" data-testid="question" data-state={undo ? "held" : "answered"} data-question={q.id}>
      {q.items.map((_, k) => (
        <Pair key={k} q={q} k={k} a={answers[k]} plain={inThread} speaker={k === 0 && speaker} />
      ))}
      {undo && (
        <button type="button" className="under" onClick={() => undoAnswer(q.id)} data-testid="question-undo">
          Undo
        </button>
      )}
    </div>
  );
}

const closedLine = (q: QuestionVm, from: From) => {
  const words = q.items[0]?.header || q.items[0]?.prompt;
  const closed = closedWords(q, from);
  if (!words) return closed;
  const said = nice(words);
  return /[.?!]$/.test(said)
    ? `${said} ${closed}`
    : `${said}, ${closed.toLowerCase().replace("inbox", "Inbox")}`;
};

function Pair({
  q,
  k,
  a,
  plain,
  speaker,
}: {
  q: QuestionVm;
  k: number;
  a?: AnswerVm;
  plain: boolean;
  speaker: React.ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const it = q.items[k];
  if (!it) return null;
  return (
    <>
      <div className={plain ? "plainsay" : "card says voice"}>
        {speaker}
        <button
          type="button"
          className="asked"
          aria-expanded={open}
          onClick={(e) => {
            unfolding(e.currentTarget);
            setOpen(!open);
          }}
          data-testid="question-fold"
        >
          {nice(it.prompt)}
        </button>
        <Unfold open={open} className="offered">
          {q.detail && <div className="cmd">{q.detail}</div>}
          {it.options.map((o, i) => (
            <p key={i} className={cx("offer t-sub", a?.chosen.includes(i) ? "t1" : "t2")}>
              <span className="grow">{nice(o.label)}</span>
              {a?.chosen.includes(i) && <Icon name="check" size={13} weight={2.8} />}
            </p>
          ))}
        </Unfold>
      </div>
      <div className="me" data-testid="question-answered">
        <div>{saidOf(q, k, a)}</div>
      </div>
    </>
  );
}
