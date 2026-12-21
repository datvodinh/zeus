import { Icon, InboxRow, SwipeDelete } from "@app/ui";
import { type KeyboardEvent, type ReactNode, useEffect } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useHold } from "../../components/menu/useHold.ts";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { isMachineAsk } from "../../feed/question/answers.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useWide } from "../../hooks/useWide.ts";
import { arrowKeys } from "../../lib/arrowKeys.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { Detail } from "./ApprovalDetail.tsx";
import { deleteWithUndo, forgetDeletes, useDeletes } from "./deletes.ts";
import { type Resolve, useHeld } from "./held.ts";
import { ItemAvatar } from "./ItemHead.tsx";
import { type Item, inboxItems, rowWords } from "./items.ts";
import { MachinePage } from "./MachinePage.tsx";
import { MessageDetail } from "./MessageDetail.tsx";
import { QuestionPage } from "./QuestionPage.tsx";
import { SignInPage } from "./SignInPage.tsx";

/** After a decision, back to the list. */
function done() {
  navigate("/inbox", true);
}

/** Inbox (design system 65): one mail-style list of what waits for you, newest first. A phone's row opens its page;
 * the desk keeps the list beside the item, the first one open until you pick. A deleted row (design system 64)
 * leaves at once with Undo. `head` is the shell's card over a list that stands alone (Getting Started). */
export function InboxScreen({ id, head }: { id?: string; head?: ReactNode }) {
  const c = useClient();
  const wide = useWide();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const held = useHeld();
  const deletes = useDeletes();
  const now = useNow(30000);
  const items = inboxItems(inbox, (x) => held.has(x) || deletes.undoable(x) || deletes.gone(x));
  const live = [...inbox.questions.map((x) => x.id), ...inbox.pending.map((a) => a.id)].join(" ");
  useEffect(() => forgetDeletes(new Set(live.split(" "))), [live]);
  const send: Resolve = (aid) => c.request("approvalResolve", { id: aid, decision: "allow", scope: "once" });
  const remove = (it: Item) => {
    if (it.kind === "question")
      deleteWithUndo(it.id, () =>
        c.request("questionAnswer", { id: it.id, answers: [], from: "inbox", dismiss: true }),
      );
    else if (it.kind === "step")
      deleteWithUndo(it.id, () =>
        c.request("approvalResolve", { id: it.id, decision: "deny", scope: "once" }),
      );
  };

  const shown = id ?? (wide ? items[0]?.open : undefined);
  const step = shown
    ? (inbox.pending.find((a) => a.id === shown) ?? inbox.decided.find((a) => a.id === shown))
    : undefined;
  const question = shown && !step ? inbox.questions.find((q) => q.id === shown) : undefined;
  const login = shown && !step && !question ? inbox.logins.find((l) => l.id === shown) : undefined;
  const open = items.find((it) => it.open === shown);
  const item = (step ?? question ?? login) && (
    <div className="page-col" data-testid="approval-detail">
      {step ? (
        step.action === "peer_message" ? (
          <MessageDetail key={step.id} a={step} held={held.has(step.id)} onDone={done} />
        ) : (
          <Detail key={step.id} a={step} held={held.has(step.id)} send={send} onDone={done} />
        )
      ) : question ? (
        isMachineAsk(question) ? (
          <MachinePage key={question.id} q={question} onDone={done} />
        ) : (
          <QuestionPage key={question.id} q={question} />
        )
      ) : (
        login && <SignInPage l={login} />
      )}
    </div>
  );
  const trash = item && open && open.kind !== "login" && (
    <button
      type="button"
      className="gbtn glass"
      aria-label="Delete"
      title="Delete"
      onClick={() => {
        remove(open);
        done();
      }}
      data-testid="item-delete"
    >
      <Icon name="trash" size="s" />
    </button>
  );
  if (item && !wide)
    return (
      <>
        <Tbar title="" left={<Back to="/inbox" label="Inbox" />} right={trash || undefined} />
        {item}
      </>
    );

  // Delete on the row that has the focus deletes it, as its menu does, and the focus goes to the row after it.
  const keys = (e: KeyboardEvent<HTMLDivElement>) => {
    arrowKeys(e);
    if (e.key !== "Delete" && e.key !== "Backspace") return;
    const rows = [...e.currentTarget.querySelectorAll<HTMLElement>(".irow")];
    const at = rows.indexOf(document.activeElement as HTMLElement);
    const it = at < 0 ? undefined : items[at];
    if (!it || it.kind === "login") return;
    e.preventDefault();
    (rows[at + 1] ?? rows[at - 1])?.focus();
    remove(it);
    if (it.open === shown) done();
  };
  const clear = inbox.loaded && items.length === 0;
  const list = (
    <div className="page-col inbox" data-testid="inbox-list">
      {!(wide && item) && head}
      {clear && (
        <div className="empty-scene" data-testid="inbox-clear">
          <Mochi state="idle" size={wide ? 140 : 200} />
          <b>Nothing needs you</b>
        </div>
      )}
      {items.length > 0 && (
        // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- the arrow keys move between its rows
        <div className="ilist" onKeyDown={keys}>
          {items.map((it) => {
            const w = rowWords(it);
            const row = (
              <InboxRow
                avatar={<ItemAvatar project={w.projectId} size={wide ? 28 : 44} />}
                project={w.project}
                ask={w.ask}
                from={w.from}
                fromMono={w.fromMono}
                age={age(it.createdMs, now)}
                selected={wide && it.open === shown}
                onClick={() => navigate(`/inbox/${it.open}`, wide)}
              />
            );
            return it.kind === "login" ? (
              <div key={it.id} data-kind={it.kind}>
                {row}
              </div>
            ) : (
              <Held key={it.id} onDelete={() => remove(it)}>
                <SwipeDelete onDelete={() => remove(it)}>{row}</SwipeDelete>
              </Held>
            );
          })}
        </div>
      )}
    </div>
  );
  if (!wide || !item)
    return (
      <>
        <Tbar title="Inbox" />
        {list}
      </>
    );
  return (
    <>
      <Tbar title="Inbox" sub={`${items.length} waiting`} right={trash || undefined} />
      <div className="isplit">
        {list}
        {item}
      </div>
    </>
  );
}

/** A row's menu, by right-click or hold: Delete, the same as the swipe. */
function Held({ onDelete, children }: { onDelete: () => void; children: ReactNode }) {
  const hold = useHold(() => ({
    testId: "inbox-menu",
    items: [
      { label: "Delete", icon: "trash", danger: true, onSelect: onDelete, testId: "hold-delete-inbox" },
    ],
  }));
  return <div {...hold}>{children}</div>;
}
