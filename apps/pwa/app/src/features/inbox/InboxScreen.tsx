import { type ApprovalVm, stepped } from "@app/client";
import { cx, SwipeDelete } from "@app/ui";
import { type KeyboardEvent, type ReactNode, useEffect } from "react";
import { type MoreItem, MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useHold } from "../../components/menu/useHold.ts";
import { outcome } from "../../feed/question/answers.ts";
import { undoAnswer } from "../../feed/question/held.ts";
import type { InInbox } from "../../feed/question/inInbox.tsx";
import { PlaceContext } from "../../hooks/page/usePlace.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { useNow } from "../../hooks/useNow.ts";
import { age } from "../../lib/format.ts";
import { later } from "../../lib/later.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { useItems } from "./count.ts";
import { ItemAsk } from "./ItemAsk.tsx";
import { ItemRow } from "./ItemRow.tsx";
import { aboutOf, type Item, named } from "./items.ts";
import { stepWords } from "./words.ts";

export interface Place extends InInbox {
  project: string;
  thread: string;
}

const pathOf = (it: Item | undefined) => (it ? `/inbox/${encodeURIComponent(it.id)}` : "/inbox");

const go = (it: Item | undefined) => navigate(pathOf(it), true);

export function InboxScreen({ id, beside }: { id?: string; beside?: (p: Place) => ReactNode }) {
  const c = useClient();
  const wide = useWideWindow();
  const now = useNow(30_000);
  const { items, loaded } = useItems();
  const found = id ? named(items, id) : undefined;
  const shown = found ?? items[0];
  const missing = loaded && !!id && !found;
  useEffect(() => {
    if (missing) navigate("/inbox", true);
  }, [missing]);

  const pass = (it: Item) => {
    const i = items.indexOf(it);
    if (it === shown) go(items[i + 1] ?? items[i - 1]);
  };
  const remove = (it: Item) => {
    if (it.kind === "login") return undefined;
    return () => {
      pass(it);
      const send =
        it.kind === "question"
          ? () => c.request("questionAnswer", { id: it.id, answers: [], from: "inbox", dismiss: true })
          : () => c.request("approvalResolve", { id: it.id, decision: "deny", scope: "once" });
      later(it.id, "Deleted", send, () => go(it));
    };
  };
  const decide = async (
    it: Item,
    a: ApprovalVm,
    decision: "allow" | "deny",
    scope: "once" | "conversation",
  ) => {
    const [yes, no] = stepWords(a).done;
    const send = () => c.request("approvalResolve", { id: a.id, decision, scope });
    if (a.action !== "pair" || decision === "deny") {
      pass(it);
      later(a.id, decision === "allow" ? yes : no, send, () => go(it));
      return;
    }
    try {
      await stepped(send);
      pass(it);
      toast(yes);
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const ask = (it: Item, from?: { who: ReactNode; at: ReactNode; look?: ReturnType<typeof useLook> }) => (
    <ItemAsk
      it={it}
      {...from}
      onAnswer={(answers) => {
        if (it.kind !== "question") return;
        pass(it);
        toast(outcome(it.q, answers), "Undo", () => {
          undoAnswer(it.id);
          go(it);
        });
      }}
      decide={(decision, scope = "once") => it.kind === "step" && void decide(it, it.a, decision, scope)}
    />
  );
  const keys = (e: KeyboardEvent<HTMLDivElement>) => {
    arrowKeys(e, ".irow");
    if (e.key !== "Delete" && e.key !== "Backspace") return;
    const rows = [...e.currentTarget.querySelectorAll<HTMLElement>(".irow")];
    const at = rows.indexOf(document.activeElement as HTMLElement);
    const it = items[at];
    const out = it && remove(it);
    if (!out) return;
    e.preventDefault();
    (rows[at + 1] ?? rows[at - 1])?.focus();
    out();
  };
  const clear = loaded && items.length === 0;
  const rows = items.map((it) => {
    const out = remove(it);
    const row =
      it === shown && !wide ? (
        <OpenCard key={it.id} it={it} now={now} onDelete={out}>
          {ask}
        </OpenCard>
      ) : (
        <ItemRow it={it} on={wide && it === shown} now={now} onOpen={() => go(it)} onDelete={out} />
      );
    if (!out) return <div key={it.id}>{row}</div>;
    return (
      <SwipeDelete key={it.id} onDelete={out}>
        {row}
      </SwipeDelete>
    );
  });
  const list = (
    <Page
      kind="list"
      tab
      title="Inbox"
      testId="inbox"
      className={wide && !clear ? "ilist" : undefined}
      onKeyDown={wide ? keys : undefined}
    >
      {clear && <Nothing words="Nothing needs you" mood="sleep" testId="inbox-clear" />}
      {items.length > 0 && (
        <div className={wide ? "irows" : "waits"} data-testid="inbox-list">
          {rows}
        </div>
      )}
    </Page>
  );
  if (!wide || !shown) return list;
  const out = remove(shown);
  const { project, thread, from } = aboutOf(shown);
  const menu: MoreItem[] = [
    ...(thread
      ? [{ label: "Open Thread", onClick: () => navigate(`/t/${thread}`), testId: "item-thread" }]
      : project
        ? [{ label: "Open Project", onClick: () => navigate(`/p/${project}`), testId: "item-project" }]
        : []),
    ...(out
      ? [{ label: "Delete", danger: true, divider: !!project, onClick: out, testId: "item-delete" }]
      : []),
  ];
  const left = (
    <NavButton icon="chevL" label="Inbox" className="to-list" onClick={() => navigate("/inbox", true)} />
  );
  return (
    <div className={cx("inbox-page", found && "picked")}>
      {list}
      <div className="iopen panel rim" key={shown.id} data-testid="approval-detail">
        <PlaceContext value="pane">
          {project && beside ? (
            beside({ project, thread, ask: ask(shown), left, menu })
          ) : (
            <Alone title={from} left={left} menu={menu}>
              {ask(shown)}
            </Alone>
          )}
        </PlaceContext>
      </div>
    </div>
  );
}

function Alone({
  title,
  left,
  menu,
  children,
}: {
  title: string;
  left: ReactNode;
  menu: MoreItem[];
  children: ReactNode;
}) {
  return (
    <Page
      kind="free"
      title={title}
      left={left}
      right={menu.length > 0 && <MoreMenu testId="item-more" items={menu} />}
    >
      <div className="center alone">
        <div className="card askcard">{children}</div>
      </div>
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
  onDelete?: () => void;
  children: (
    it: Item,
    from: { who: ReactNode; at: ReactNode; look?: ReturnType<typeof useLook> },
  ) => ReactNode;
}) {
  const { from, project, thread } = aboutOf(it);
  const look = useLook(project);
  const hold = useHold(() =>
    onDelete
      ? {
          testId: "inbox-menu",
          items: [{ label: "Delete", danger: true, onSelect: onDelete, testId: "hold-delete-inbox" }],
        }
      : null,
  );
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
