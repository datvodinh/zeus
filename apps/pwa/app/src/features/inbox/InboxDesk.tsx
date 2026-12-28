import type { ReactNode } from "react";
import { type MoreItem, MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import type { InInbox } from "../../feed/question/inInbox.tsx";
import { navigate } from "../../lib/router.ts";
import { aboutOf } from "./items.ts";
import { useQueue } from "./useQueue.tsx";

export interface Place extends InInbox {
  project: string;
  thread: string;
}

/** What is open of the Inbox: the chat or the thread that asks, with its question in the place of the message box. All else
 *  that waits is in the list beside it (`InboxColumn`). */
export function InboxDesk({ id, beside }: { id?: string; beside?: (p: Place) => ReactNode }) {
  const { shown, loaded, remove, ask } = useQueue(id);
  if (!shown)
    return (
      <Page kind="list" tab title="Inbox" testId="inbox" className="listed">
        {loaded && <Nothing words="Nothing needs you" mood="sleep" testId="inbox-clear" />}
      </Page>
    );
  const { project, thread, from } = aboutOf(shown);
  const menu: MoreItem[] = [
    ...(thread
      ? [{ label: "Open Thread", onClick: () => navigate(`/t/${thread}`), testId: "item-thread" }]
      : project
        ? [{ label: "Open Project", onClick: () => navigate(`/p/${project}`), testId: "item-project" }]
        : []),
    { label: "Delete", danger: true, divider: !!project, onClick: remove(shown), testId: "item-delete" },
  ];
  return (
    <div data-testid="inbox">
      <div key={shown.id} data-testid="approval-detail">
        {project && beside ? (
          beside({ project, thread, ask: ask(shown), menu })
        ) : (
          <Page kind="free" title={from} right={<MoreMenu testId="item-more" items={menu} />}>
            <div className="center alone">
              <div className="card askcard">{ask(shown)}</div>
            </div>
          </Page>
        )}
      </div>
    </div>
  );
}
