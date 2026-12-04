import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { GitMark } from "../../components/git/index.ts";
import { ThreadTag } from "../../components/thread/ThreadTag.tsx";
import { clock } from "../../lib/format.ts";
import type { Change } from "./useChange.ts";

const words: Record<string, string> = { open: "Open", merged: "Merged", closed: "Closed", draft: "Draft" };

const states: Record<string, string> = {
  working: "Working",
  needs_you: "Needs you",
  review_ready: "Ready for review",
  done: "Done",
  failed: "Failed",
  paused: "Paused",
};

const marks: Record<string, ReactNode> = {
  working: <span className="pulse" />,
  needs_you: <span className="dot" />,
  review_ready: <Icon name="check" size="xs" />,
  done: <Icon name="check" size="xs" />,
  failed: <span className="dot err" />,
};

/** The first lines of a pull request, or of a thread's work before it is one. */
export function ChangeHead({ change }: { change: Change }) {
  const { pull, work, thread } = change;
  if (pull)
    return (
      <div className="ghead" data-testid="change-head">
        <h1 data-testid="change-title">{pull.title}</h1>
        <div className="gstate" data-testid="change-state">
          <GitMark state={pull.state} />
          <b className={`gword ${pull.state}`}>{words[pull.state] ?? pull.state}</b>
          <i>·</i>
          <span className="mono l2">#{pull.number}</span>
          {pull.thread && (
            <>
              <i>·</i>
              <ThreadTag id={pull.thread} title={pull.threadTitle} thread={thread} />
            </>
          )}
        </div>
        <div className="gbranch mono" data-testid="change-branch">
          {pull.head} <i>→</i> {pull.base}
        </div>
      </div>
    );
  if (!work) return null;
  const off = !work.machineOnline && work.machineName;
  const asOf = Number(work.asOfMs);
  return (
    <div className="ghead" data-testid="change-head">
      <h1 data-testid="change-title">{thread?.title}</h1>
      <div className="gstate l2" data-testid="change-state">
        {off ? (
          <>
            <span className="gring" /> {work.machineName} is offline
          </>
        ) : (
          <>
            {thread && marks[thread.state]}
            {thread && (states[thread.state] ?? thread.state)}
            {thread && asOf > 0 && (
              <>
                <i>·</i> <span className="mono">{clock(asOf)}</span>
              </>
            )}
          </>
        )}
      </div>
      <div className="gbranch" data-testid="change-branch">
        <span className="mono">{work.branch}</span>
        {off && asOf > 0 ? (
          <>
            {" "}
            <i>·</i> as of <span className="mono">{clock(asOf)}</span>
          </>
        ) : (
          !work.pushed && (
            <>
              {" "}
              <i>·</i> not pushed yet
            </>
          )
        )}
      </div>
    </div>
  );
}
