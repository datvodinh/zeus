import type { Item } from "@app/client";
import type { ReactNode } from "react";
import { SentFiles } from "../components/files/SentFiles.tsx";
import { mark } from "../lib/format.ts";
import { Brief } from "./Brief.tsx";
import { briefLines } from "./briefFold.ts";
import { CoordinatorLabel } from "./CoordinatorLabel.tsx";
import { Fold } from "./Fold.tsx";

/** The line above a thread's start: who started it and when. A schedule's own line already says when it runs. */
export function startLine(title: string, by: string, when: string): string {
  return by === "schedule" || !when ? title : `${title} \u00b7 ${when}`;
}

/** The coordinator's note to a thread, where it arrived (design system 67 and 70): a bubble of the page's second
 * gray, as wide as its words and never wider than the column, under the project's Mochi and "Coordinator". A long
 * one folds as the brief does: six lines, then Show more. */
export function GrayBubble({
  project,
  testId,
  children,
}: {
  project: string;
  testId?: string;
  children: ReactNode;
}) {
  return (
    <div className="cbub" data-testid={testId}>
      <CoordinatorLabel project={project} />
      <Fold lines={briefLines} className="ctext" testId="note-text" moreId="note-more">
        {children}
      </Fold>
    </div>
  );
}

/** How a thread started, the first row of its page: a line saying who started it and when, your own messages word
 * for word with their files, then the brief its agent got, folded when it is long (`Brief`). A thread you started
 * shows only your words. */
export function Started({
  item,
  project,
  prose,
}: {
  item: Extract<Item, { type: "started" }>;
  project: string;
  /** Draws the brief's Markdown the way the feed draws a message. */
  prose: (text: string) => ReactNode;
}) {
  return (
    <div className="col started" data-testid="thread-start">
      <div className="start-line" data-testid="thread-start-line">
        {startLine(item.title, item.by, mark(item.tsMs))}
      </div>
      {item.from.map((m, i) => (
        <div className="col start-from" key={m.id || i}>
          <SentFiles project={project} files={m.files} />
          {m.text && (
            <div className="me" data-testid="you-message">
              {m.text}
            </div>
          )}
        </div>
      ))}
      {item.brief && (
        <Brief
          label={
            item.by === "coordinator" ? (
              <CoordinatorLabel project={project} name={item.briefLabel} />
            ) : (
              item.briefLabel && <div className="cbub-label">{item.briefLabel}</div>
            )
          }
        >
          {prose(item.brief)}
        </Brief>
      )}
    </div>
  );
}
