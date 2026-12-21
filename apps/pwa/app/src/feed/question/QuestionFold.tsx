import type { AnswerVm, QuestionVm } from "@app/client";
import { Icon } from "@app/ui";
import { closedWords, folded } from "./answers.ts";

/** An answered question as one line a question (design system 71): the question in small, the answer under it. Undo
 * for the five seconds the answer is held, then a chevron that shows the options again. */
export function QuestionFold({
  q,
  from,
  shown,
  onUndo,
  onOpen,
}: {
  q: QuestionVm;
  from: string;
  shown: AnswerVm[];
  onUndo?: () => void;
  onOpen: () => void;
}) {
  const closed = q.state === "closed";
  const rows = closed ? q.items.slice(0, 1) : q.items;
  const lines = (
    <span className="qfolds">
      {rows.map((_, k) => {
        const f = folded(q, k, shown[k]);
        return (
          <span className="qfold" key={k} data-testid="question-summary">
            <span className="qsmall">{f.small}</span>
            {closed ? (
              <span className="qsaid plain" data-testid="question-closed">
                {closedWords(q, from)}
              </span>
            ) : (
              <span className="qsaid" data-testid="question-answered">
                <Icon name={f.no ? "no" : "check"} size="xs" />
                <b>{f.said}</b>
              </span>
            )}
          </span>
        );
      })}
    </span>
  );
  if (onUndo)
    return (
      <div className="qfolded">
        {lines}
        <button type="button" className="qundo" onClick={onUndo} data-testid="question-undo">
          Undo
        </button>
      </div>
    );
  return (
    <button
      type="button"
      className="qfolded"
      aria-expanded="false"
      onClick={onOpen}
      data-testid="question-fold"
    >
      {lines}
      <span className="qtail">
        <Icon name="chevD" size="xs" />
      </span>
    </button>
  );
}
