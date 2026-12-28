import { SwipeDelete, useDesk } from "@app/ui";
import type { ReactNode } from "react";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useHold } from "../../components/menu/useHold.ts";
import { useLook } from "../../hooks/useLook.ts";
import { useNow } from "../../hooks/useNow.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { InboxDesk, type Place } from "./InboxDesk.tsx";
import { ItemRow } from "./ItemRow.tsx";
import { aboutOf, type Item } from "./items.ts";
import { type AskHead, openItem, useQueue } from "./useQueue.tsx";

export function InboxScreen({ id, beside }: { id?: string; beside?: (p: Place) => ReactNode }) {
  return useDesk() ? <InboxDesk id={id} beside={beside} /> : <InboxPhone id={id} />;
}

function InboxPhone({ id }: { id?: string }) {
  const now = useNow(30_000);
  const { items, loaded, shown, remove, ask } = useQueue(id);
  return (
    <Page kind="list" tab title="Inbox" testId="inbox">
      {loaded && items.length === 0 && (
        <Nothing words="Nothing needs you" mood="sleep" testId="inbox-clear" />
      )}
      {items.length > 0 && (
        <div className="waits" data-testid="inbox-list">
          {items.map((it) => (
            <SwipeDelete key={it.id} onDelete={remove(it)}>
              {it === shown ? (
                <OpenCard it={it} now={now} onDelete={remove(it)}>
                  {ask}
                </OpenCard>
              ) : (
                <ItemRow it={it} on={false} now={now} onOpen={() => openItem(it)} onDelete={remove(it)} />
              )}
            </SwipeDelete>
          ))}
        </div>
      )}
    </Page>
  );
}

function OpenCard({
  it,
  now,
  onDelete,
  children,
}: {
  it: Item;
  now: number;
  onDelete: () => void;
  children: (it: Item, from: AskHead) => ReactNode;
}) {
  const { from, project, thread } = aboutOf(it);
  const look = useLook(project);
  const hold = useHold(() => ({
    testId: "inbox-menu",
    items: [{ label: "Delete", danger: true, onSelect: onDelete, testId: "hold-delete-inbox" }],
  }));
  const to = thread ? `/t/${thread}` : project && `/p/${project}`;
  const who = to ? (
    <button type="button" className="press one" onClick={() => navigate(to)} data-testid="item-from">
      {from}
    </button>
  ) : (
    from
  );
  return (
    <div className="open-card">
      <div className="card askcard" {...hold} data-testid="approval-detail">
        {children(it, {
          who,
          at: <span data-age="">{age(it.createdMs, now)}</span>,
          look: project ? look : undefined,
        })}
      </div>
    </div>
  );
}
