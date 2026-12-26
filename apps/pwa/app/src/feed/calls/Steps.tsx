import type { StepRowVm } from "@app/client";
import { cx, Icon, Unfold } from "@app/ui";
import { useEffect } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { type CallsRow, toolsOf } from "./group.ts";
import { runsOf } from "./runs.ts";
import { StepBody } from "./StepBody.tsx";
import { StepRow, StepRun } from "./StepRow.tsx";
import type { StepsOf } from "./useSteps.ts";
import { type Live, lineWords, shown } from "./words.ts";

interface StepsProps {
  row: CallsRow;
  live: Live;
  counted: boolean;
  open: boolean;
  onToggle: () => void;
  steps: StepsOf;
  thread: string;
}

export function Steps({ row, live, counted, open, onToggle, steps, thread }: StepsProps) {
  const line = lineWords(row.entries, live, counted);
  const entries = shown(row.entries, live);
  const only = entries.length === 1 && line ? entries[0] : undefined;
  const stepOf = (id: string): StepRowVm | undefined => steps.byCall.get(id);
  const missing = open && steps.more && entries.some((e) => e.kind === "call" && !stepOf(e.id));
  const { next, count } = steps;
  useEffect(() => {
    if (missing) next();
  }, [missing, next, count]);
  return (
    <>
      {line && (
        <button
          type="button"
          className={cx("quiet", counted && "flush", open && "on")}
          aria-expanded={open}
          onClick={(e) => {
            unfolding(e.currentTarget);
            onToggle();
          }}
          data-testid="calls-line"
          data-calls={toolsOf(row).length}
        >
          <span className="one">{[line.words, line.failed].filter(Boolean).join(", ")}</span>
          <Icon name="chevR" size={11} weight={2.8} />
        </button>
      )}
      <Unfold open={open} className="under-line">
        {only ? (
          <div className="alone-step">
            <StepBody entry={only} step={stepOf(only.id)} live={live} thread={thread} />
          </div>
        ) : (
          <div className="card steps" data-testid="calls-list">
            {runsOf(entries, live).map((run) => {
              const [first] = run;
              if (!first) return null;
              return run.length > 1 ? (
                <StepRun key={`run:${first.id}`} entries={run} {...{ stepOf, live, thread }} />
              ) : (
                <StepRow key={first.id} entry={first} {...{ stepOf, live, thread }} />
              );
            })}
          </div>
        )}
      </Unfold>
    </>
  );
}
