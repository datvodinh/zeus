import type { AnswerVm, QuestionVm } from "@app/client";
import { AnswerField, cx, Icon, type Look } from "@app/ui";
import { type ReactNode, useRef } from "react";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useConnection } from "../../hooks/useClient.ts";
import { nice } from "../../lib/format.ts";
import { isApple } from "../../lib/window/appearance.ts";
import { AskFrom } from "./AskFrom.tsx";
import { type From, isConfirm, isMachineAsk, mainOf } from "./answers.ts";
import { MachineLine } from "./MachineLine.tsx";
import { Tuck } from "./Tuck.tsx";
import { useAnswer } from "./useAnswer.ts";
import { useAskKeys } from "./useAskKeys.ts";

const LONG = 130;

export interface AskProps {
  q: QuestionVm;
  from: From;
  who?: ReactNode;
  look?: Look;
  at?: ReactNode;
  onTuck?: () => void;
  onDone?: (answers: AnswerVm[]) => void;
  keys?: boolean;
}

export function Ask({ q, from, who, look, at, onTuck, onDone, keys = true }: AskProps) {
  const wide = useWideWindow();
  const away = useConnection() !== "open";
  const box = useRef<HTMLDivElement>(null);
  const a = useAnswer(q, from, onDone);
  const { it, step } = a;
  const confirm = isConfirm(q);
  useAskKeys(box, wide && keys && !away, {
    choose: a.choose,
    count: confirm ? 0 : (it?.options.length ?? 0),
    yes: confirm ? () => a.choose(0) : undefined,
    no: confirm ? () => a.choose(1) : undefined,
  });
  if (!it) return null;
  const machine = isMachineAsk(q) ? q.machines[step] : undefined;
  const main = mainOf(q, it);
  const field = q.allowText && (
    <AnswerField
      key={step}
      placeholder={wide ? "Your own words" : "Answer in your own words"}
      onSend={a.say}
      off={away}
      testId="question-text"
    />
  );
  return (
    <div className="ask" ref={box} data-testid="question" data-state="open" data-question={q.id}>
      <div className="words">
        <AskFrom
          look={look}
          who={who}
          at={at}
          step={q.items.length > 1 ? [step + 1, q.items.length] : undefined}
        />
        <div className={cx("q", it.prompt.length > LONG && "long")} data-testid="item-title">
          {nice(it.prompt)}
        </div>
        {machine && <MachineLine m={machine} />}
      </div>
      {q.detail && !machine && (
        <div className="cmd" data-testid="command">
          {q.detail}
        </div>
      )}
      {confirm ? (
        <Confirm onPick={a.choose} field={wide && field} away={away} />
      ) : (
        <>
          <div className="choices">
            {it.options.map((o, i) => {
              const on = a.chosen.includes(i);
              return (
                <button
                  type="button"
                  key={i}
                  className={cx("choice press", (it.multi ? on : i === main) && "main", o.detail && "k-two")}
                  aria-pressed={it.multi ? on : undefined}
                  disabled={away}
                  onClick={() => a.choose(i)}
                  data-testid="question-option"
                >
                  <span className="t-strong">{nice(o.label)}</span>
                  {o.detail && <span className="t-sub t2">{nice(o.detail)}</span>}
                  {it.multi && on ? (
                    <span className="hint on">
                      <Icon name="check" size={13} />
                    </span>
                  ) : (
                    i < 9 && keys && <span className="hint">{i + 1}</span>
                  )}
                </button>
              );
            })}
          </div>
          {(it.multi || (wide && field)) && (
            <div className="arow">
              {wide ? field || <span className="grow" /> : null}
              {it.multi && (
                <button
                  type="button"
                  className="btn press main"
                  disabled={away || !a.chosen.length}
                  onClick={a.next}
                  data-testid="question-next"
                >
                  {step + 1 < q.items.length ? "Next" : "Done"}
                </button>
              )}
            </div>
          )}
        </>
      )}
      {!wide && field}
      {onTuck && <Tuck onTuck={onTuck} />}
    </div>
  );
}

function Confirm({ onPick, field, away }: { onPick: (i: number) => void; field: ReactNode; away: boolean }) {
  const wide = useWideWindow();
  const key = isApple() ? "⌘" : "Ctrl ";
  const buttons = (
    <>
      <button
        type="button"
        className="btn press"
        disabled={away}
        onClick={() => onPick(1)}
        data-testid="question-option"
      >
        Don’t Allow
        <span className="hint">{key}⌫</span>
      </button>
      <button
        type="button"
        className="btn press main"
        disabled={away}
        onClick={() => onPick(0)}
        data-testid="question-option"
      >
        Allow
        <span className="hint">{key}↩</span>
      </button>
    </>
  );
  if (!wide) return <div className="pair">{buttons}</div>;
  return (
    <div className="arow">
      {field || <span className="grow" />}
      {buttons}
    </div>
  );
}
