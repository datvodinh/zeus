import { type ReactNode, useRef } from "react";
import type { MoreItem } from "../../components/chrome/MoreMenu.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import type { InInbox } from "../../feed/question/inInbox.tsx";
import { navigate } from "../../lib/router.ts";
import { InboxAlone } from "./InboxAlone.tsx";
import { aboutOf } from "./items.ts";
import { useQueue } from "./useQueue.tsx";
import { useUndoSeat } from "./useUndoSeat.ts";

export interface Place extends InInbox {
  project: string;
  thread: string;
}

/** What is open of the Inbox: the chat or the thread that asks, with its question in the place of the message box, or a page of
 *  its own (`InboxAlone`). All else that waits is in the list beside it (`InboxColumn`). */
export function InboxDesk({ id, beside }: { id?: string; beside?: (p: Place) => ReactNode }) {
  const { shown, loaded, remove, ask } = useQueue(id);
  const page = useRef<HTMLDivElement>(null);
  useUndoSeat(page, shown?.id);
  if (!shown)
    return (
      <div ref={page} data-testid="inbox">
        <Page kind="list" tab title="Inbox" className="listed">
          {loaded && <Nothing words="Nothing needs you" mood="sleep" testId="inbox-clear" />}
        </Page>
      </div>
    );
  const { project, thread, from, machine, kind } = aboutOf(shown);
  const menu: MoreItem[] = [
    ...(thread
      ? [{ label: "Open Thread", onClick: () => navigate(`/t/${thread}`), testId: "item-thread" }]
      : project
        ? [{ label: "Open Project", onClick: () => navigate(`/p/${project}`), testId: "item-project" }]
        : []),
    { label: "Delete", danger: true, divider: !!project, onClick: remove(shown), testId: "item-delete" },
  ];
  return (
    <div ref={page} data-testid="inbox">
      <div key={shown.id} data-testid="approval-detail">
        {project && beside ? (
          beside({ project, thread, ask: ask(shown), menu })
        ) : (
          <InboxAlone name={machine || from} kind={kind} menu={menu}>
            {ask(shown, { alone: true })}
          </InboxAlone>
        )}
      </div>
    </div>
  );
}
