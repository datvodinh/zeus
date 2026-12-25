import type { Item, PullVm, ThreadVm } from "@app/client";
import { cx, type Look } from "@app/ui";
import { type ReactNode, useLayoutEffect, useState } from "react";
import { outbox, type Post } from "../components/upload/outbox.ts";
import { useLater } from "../lib/later.ts";
import { removal } from "./actions/actions.ts";
import { DeletedLine } from "./actions/Marks.tsx";
import type { At } from "./at.ts";
import { toolsOf } from "./calls/group.ts";
import { useSteps } from "./calls/useSteps.ts";
import { isRunning, type Live } from "./calls/words.ts";
import { FeedItem } from "./FeedItem.tsx";
import { postItem } from "./message/Posted.tsx";
import type { Now } from "./now.ts";
import { ChangeRows } from "./Outputs.tsx";
import { useOpenQuestions } from "./question/AskOr.tsx";
import { askingOf } from "./question/answers.ts";
import { useHeld } from "./question/held.ts";
import { type FeedRow, rowsOf, sameSpeaker } from "./rows.ts";
import { Tail } from "./Tail.tsx";

const noThreads: ThreadVm[] = [];
const noPulls: PullVm[] = [];
const noPosts: Post[] = [];

interface FeedProps {
  items: Item[];
  stream: string;
  project: string;
  look: Look;
  now: Now;
  live: Live;
  loaded?: boolean;
  thread?: ThreadVm | null;
  threads?: ThreadVm[];
  pulls?: PullVm[];
  posts?: Post[];
  onEdit?: (text: string) => void;
  end?: ReactNode;
  endId?: string;
  aside?: ReactNode;
}

export function Feed(props: FeedProps) {
  const { items, stream, project, look, now, live, thread, threads = noThreads, pulls = noPulls } = props;
  const { loaded = true, posts = noPosts, onEdit, end, endId, aside } = props;
  const inThread = stream.startsWith("thread:");
  const out = useLater();
  const held = useHeld();
  const [open, setOpen] = useState<ReadonlySet<string>>(new Set());
  const steps = useSteps(inThread ? stream.slice("thread:".length) : "");
  const rows = rowsOf(
    items.filter((it) => !marksOf(it)?.deleted && !out.get(removal(it.id))?.sent),
    inThread,
    held,
  );
  const found = outbox.pair(items, posts);
  useLayoutEffect(() => outbox.arrived(found));
  const landed = new Set(found.values());
  const [first, setFirst] = useState<ReadonlySet<string> | null>(null);
  if (!first && loaded) setFirst(new Set([...rows.map((r) => r.id), ...(endId ? [endId] : [])]));
  const isNew = (id: string) => !!first && !first.has(id);
  const at: At = {
    stream,
    project,
    inThread,
    thread,
    threads,
    pulls,
    base: inThread ? `/t/${stream.slice("thread:".length)}` : `/p/${project}`,
    asking: askingOf(useOpenQuestions(items)),
    live,
    steps,
    onEdit,
    open,
    toggle: (id) =>
      setOpen((was) => {
        const next = new Set(was);
        if (!next.delete(id)) next.add(id);
        return next;
      }),
  };
  const hand = rows.findLast((r) => r.type === "calls" && toolsOf(r).some(isRunning))?.id;
  const turns = rows.map((r, i) =>
    r.type === "time" ? (
      <div key={r.id} className="when" data-testid="feed-time">
        <FeedItem r={r} at={at} />
      </div>
    ) : (
      <div key={found.get(r.id) ?? outbox.keyOf(r.id)} className={cx("turn", isNew(r.id) && "new")}>
        {out.has(removal(r.id)) ? (
          <DeletedLine id={r.id} theirs={!isYours(r)} />
        ) : (
          <FeedItem r={r} at={at} continued={sameSpeaker(rows[i - 1], r)} />
        )}
      </div>
    ),
  );
  for (const p of posts)
    if (!landed.has(p.id))
      turns.push(
        <div key={p.id} className="turn new" data-testid="pending-message" data-state={p.state}>
          <FeedItem r={postItem(p)} at={at} post={p} />
        </div>,
      );
  return (
    <>
      {turns}
      <ChangeRows at={at} />
      {endId ? (
        <div key={endId} className={cx("turn", isNew(endId) && "new")}>
          {end}
        </div>
      ) : (
        end
      )}
      <Tail
        now={now}
        look={look}
        open={!!hand && open.has(hand)}
        onOpen={hand ? () => at.toggle(hand) : undefined}
      >
        {aside}
      </Tail>
    </>
  );
}

const isYours = (r: FeedRow) => r.type === "you" || (r.type === "message" && r.author === "human");

const marksOf = (it: Item) =>
  it.type === "message" || it.type === "you" || it.type === "agent" ? it.marks : undefined;
