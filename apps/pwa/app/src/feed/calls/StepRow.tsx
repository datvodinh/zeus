import type { StepRowVm } from "@app/client";
import { cx, Unfold } from "@app/ui";
import { useState } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { useNow } from "../../hooks/useNow.ts";
import { took } from "../../lib/format.ts";
import type { Entry } from "./group.ts";
import { StepBody } from "./StepBody.tsx";
import { changedOf, clockOf, failureOf, isRunning, kindOf, type Live, thoughtMs, titleOf } from "./words.ts";

export interface StepProps {
  entry: Entry;
  step?: StepRowVm;
  live: Live;
  thread: string;
}

export function StepRow({ entry, step, live, thread }: StepProps) {
  const [open, setOpen] = useState(false);
  const call = entry.kind === "call" ? entry.tool : undefined;
  const runs = !!call && live.inTurn && isRunning(call);
  const bad = call ? failureOf(call) : "";
  const time = call
    ? step
      ? step.atMs - entry.tsMs
      : 0
    : thoughtMs(entry as Extract<Entry, { kind: "thought" }>);
  const aside = bad || (call && changedOf(call)) || (time > 0 ? took(time) : "");
  return (
    <>
      <button
        type="button"
        className={cx("rowpress", !runs && "was")}
        aria-expanded={open}
        onClick={(e) => {
          unfolding(e.currentTarget);
          setOpen(!open);
        }}
        data-testid="call-row"
        data-kind={call ? kindOf(call) : "thought"}
        data-call={entry.id}
      >
        <span className="grow one">{call ? titleOf(call, runs) : "Thought"}</span>
        {runs && !live.blocked ? (
          <Clock from={entry.tsMs} />
        ) : (
          aside && <span className={cx("num", bad ? "red" : "t3")}>{aside}</span>
        )}
      </button>
      <Unfold open={open} className="outw">
        <StepBody entry={entry} step={step} live={live} thread={thread} />
      </Unfold>
    </>
  );
}

function Clock({ from }: { from: number }) {
  return <span className="num t3">{clockOf(useNow(1000) - from)}</span>;
}
