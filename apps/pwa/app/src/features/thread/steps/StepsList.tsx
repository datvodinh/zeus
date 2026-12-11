import type { StepRowVm } from "@app/client";
import { Icon } from "@app/ui";
import type { UIEvent } from "react";
import { useStickToBottom } from "../../../hooks/useStickToBottom.ts";
import { clock } from "../../../lib/format.ts";
import { useSteps } from "./useSteps.ts";

/** Opens the feed's tool call a step came with, as a tap on its row in the conversation would. */
function openCall(call: string) {
  const row = document.querySelector<HTMLButtonElement>(
    `[data-calls~="${call.replaceAll(/["\\]/g, "\\$&")}"]`,
  );
  if (!row) return;
  row.scrollIntoView({ block: "center" });
  if (row.getAttribute("aria-expanded") === "false") row.click();
}

/** A thread's steps under its screen (contract 15), oldest first: the time, a glyph and the label. A computer step
 * shows the screen as it was in the screen's place; a tool step opens its call. */
export function StepsList({
  thread,
  picked,
  onPick,
}: {
  thread: string;
  picked?: number;
  onPick: (s: StepRowVm) => void;
}) {
  const { view, next } = useSteps(thread);
  const box = useStickToBottom(view.rows.length);
  const onScroll = (e: UIEvent<HTMLDivElement>) => {
    const el = e.currentTarget;
    if (view.more && view.loaded && el.scrollTop + el.clientHeight >= el.scrollHeight - 40) next();
  };
  return (
    <div className="steps" ref={box} onScroll={onScroll} hidden={view.rows.length === 0} data-testid="steps">
      {view.rows.map((s) => {
        const failed = s.status === "failed";
        return (
          <button
            type="button"
            key={s.index}
            className={`srow${failed ? " failed" : ""}`}
            aria-pressed={picked === s.index}
            onClick={() => (s.kind === "computer" ? onPick(s) : openCall(s.call))}
            data-testid="step-row"
            data-kind={s.kind}
          >
            <span className="mono">{clock(s.atMs)}</span>
            <Icon name={failed ? "x" : s.kind === "computer" ? "cursor" : "term"} size="xs" />
            <b>{s.label}</b>
            {failed && <small className="red">Failed</small>}
          </button>
        );
      })}
    </div>
  );
}
