import { SwipeDelete } from "@app/ui";
import type { KeyboardEvent } from "react";
import { SideList } from "../../components/list/SideList.tsx";
import { useNow } from "../../hooks/useNow.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { ItemRow } from "./ItemRow.tsx";
import { openItem, useQueue } from "./useQueue.tsx";

/** All that waits for you, in the place of the projects. What is open of it fills the page beside (`InboxDesk`). */
export function InboxColumn({ id }: { id?: string }) {
  const now = useNow(30_000);
  const { items, shown, remove } = useQueue(id);
  const keys = (e: KeyboardEvent<HTMLElement>) => {
    arrowKeys(e, ".irow");
    if (e.key !== "Delete" && e.key !== "Backspace") return;
    const rows = [...e.currentTarget.querySelectorAll<HTMLElement>(".irow")];
    const at = rows.indexOf(document.activeElement as HTMLElement);
    const it = items[at];
    if (!it) return;
    e.preventDefault();
    (rows[at + 1] ?? rows[at - 1])?.focus();
    remove(it)();
  };
  return (
    <SideList title="Inbox" stands onKeyDown={keys} testId="inbox-list">
      {items.map((it) => (
        <SwipeDelete key={it.id} onDelete={remove(it)}>
          <ItemRow it={it} on={it === shown} now={now} onOpen={() => openItem(it)} onDelete={remove(it)} />
        </SwipeDelete>
      ))}
    </SideList>
  );
}
