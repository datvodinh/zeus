import { cx, Icon, Unfold } from "@app/ui";
import type { ReactNode } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { navigate } from "../../lib/router.ts";
import type { At } from "../at.ts";
import type { Line } from "../hang.ts";
import { markdown } from "../Markdown.tsx";
import { Curve, Stem } from "./Curve.tsx";
import { ThreadName } from "./ThreadName.tsx";

interface LinesProps {
  lines: Line[];
  at: At;
  alone: boolean;
  /** Those that came while the words over them were read. */
  late: (id: string) => boolean;
}

/** The threads a message started and what was told to them, under its words. */
export function Lines({ lines, at, alone, late }: LinesProps) {
  return (
    <div className={cx("curves", alone && "alone")}>
      {lines.map((l, i) => {
        const goesOn = i < lines.length - 1;
        return (
          <div key={l.id} className={cx(late(l.id) && "new")}>
            {l.type === "started" ? (
              <ThreadName
                id={l.thread.id}
                title={l.thread.title}
                thread={at.threads.find((t) => t.id === l.thread.id) ?? l.thread}
                side="below"
                goesOn={goesOn}
                testId="thread-chip"
              />
            ) : (
              <Told l={l} at={at} goesOn={goesOn}>
                {markdown(l.text, at)}
              </Told>
            )}
            {goesOn && <Stem />}
          </div>
        );
      })}
    </div>
  );
}

interface ToldProps {
  l: Extract<Line, { type: "relay" }>;
  at: At;
  goesOn: boolean;
  children: ReactNode;
}

function Told({ l, at, goesOn, children }: ToldProps) {
  const open = at.opened.has(l.id);
  const title = at.threads.find((t) => t.id === l.thread)?.title || l.threadTitle || "the thread";
  return (
    <>
      <button
        type="button"
        className={cx("curved", open && "open")}
        data-side="below"
        aria-expanded={open}
        onClick={(e) => {
          unfolding(e.currentTarget);
          at.opened.toggle(l.id);
        }}
        data-testid="relay-sent"
      >
        <Curve side="below" goesOn={goesOn} />
        <span className="one">{`Told ${title}`}</span>
        <Icon name="chevR" size={11} weight={2.8} />
      </button>
      <Unfold open={open}>
        <div className="passed">
          <div className="voice" data-testid="relay-body">
            {children}
          </div>
          <button type="button" onClick={() => navigate(`/t/${l.thread}`)} data-testid="relay-open">
            Open Thread
          </button>
        </div>
      </Unfold>
    </>
  );
}
