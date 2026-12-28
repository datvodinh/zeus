import type { StepRowVm } from "@app/client";
import { cx, Icon, Unfold, useDesk } from "@app/ui";
import type { ReactNode } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { useNow } from "../../hooks/useNow.ts";
import { took } from "../../lib/format.ts";
import { type Entry, toolIn } from "./group.ts";
import type { Opened } from "./opened.ts";
import { StepBody } from "./StepBody.tsx";
import {
  changedOf,
  clockOf,
  failureOf,
  isRunning,
  kindOf,
  type Live,
  summary,
  thoughtMs,
  titleOf,
} from "./words.ts";

interface Around {
  stepOf: (id: string) => StepRowVm | undefined;
  live: Live;
  thread: string;
  opened: Opened;
}

export interface StepProps extends Omit<Around, "stepOf" | "opened"> {
  entry: Entry;
  step?: StepRowVm;
}

export function StepRow({ entry, stepOf, live, thread, opened }: Around & { entry: Entry }) {
  const step = stepOf(entry.id);
  const call = toolIn(entry);
  const runs = !!call && live.inTurn && isRunning(call);
  const bad = call ? failureOf(call) : "";
  const time = entry.kind === "thought" ? thoughtMs(entry) : step ? step.atMs - entry.tsMs : 0;
  const aside = bad || (call && changedOf([call])) || (time > 0 ? took(time) : "");
  return (
    <Line
      id={entry.id}
      opened={opened}
      words={call ? titleOf(call, runs) : "Thought"}
      aside={
        runs && !live.blocked ? (
          <Clock from={entry.tsMs} />
        ) : (
          aside && <span className={cx("num", bad ? "red" : "t3")}>{aside}</span>
        )
      }
      runs={runs}
      moves={runs && !live.blocked}
      failed={!!bad}
      inside="outw"
      data={{
        "data-testid": "call-row",
        "data-kind": call ? kindOf(call) : "thought",
        "data-call": entry.id,
      }}
    >
      <StepBody entry={entry} step={step} live={live} thread={thread} />
    </Line>
  );
}

export function StepRun({ id, entries, ...around }: Around & { id: string; entries: Entry[] }) {
  const tools = entries.flatMap((e) => toolIn(e) ?? []);
  const changed = changedOf(tools);
  return (
    <Line
      id={id}
      opened={around.opened}
      words={summary(tools)}
      aside={changed && <span className="num t3">{changed}</span>}
      inside="run"
      data={{ "data-testid": "call-group" }}
    >
      {entries.map((e) => (
        <StepRow key={e.id} entry={e} {...around} />
      ))}
    </Line>
  );
}

function Line({
  id,
  opened,
  words,
  aside,
  runs,
  moves,
  failed,
  inside,
  data,
  children,
}: {
  id: string;
  opened: Opened;
  words: string;
  aside: ReactNode;
  runs?: boolean;
  moves?: boolean;
  failed?: boolean;
  inside: string;
  data: Record<`data-${string}`, string>;
  children: ReactNode;
}) {
  const wide = useDesk();
  const open = opened.has(id);
  return (
    <>
      <button
        type="button"
        className={cx("sline rowpress", !runs && "was")}
        aria-expanded={open}
        onClick={(e) => {
          unfolding(e.currentTarget);
          opened.toggle(id);
        }}
        {...data}
      >
        {!wide && (
          <span className="mark">
            {moves ? (
              <i />
            ) : (
              <Icon name={failed ? "x" : "check"} size={14} className={failed ? "red" : undefined} />
            )}
          </span>
        )}
        <span className="grow one">{words}</span>
        {aside}
      </button>
      <Unfold open={open} className={inside}>
        {children}
      </Unfold>
    </>
  );
}

function Clock({ from }: { from: number }) {
  return <span className="num t3">{clockOf(useNow(1000) - from)}</span>;
}
