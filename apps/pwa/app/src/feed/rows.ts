import type { Item, ThreadVm } from "@app/client";
import { fold, type Row } from "./calls/group.ts";
import { endOf, type HungRow, hang, keyOf, linesOf, readsOf, startOf } from "./hang.ts";

export interface TimeRow {
  type: "time";
  id: string;
  of: string;
  tsMs: number;
}

export type FeedRow = HungRow | TimeRow;

const GAP = 3_600_000;

export const ended = (reason: string) => !!reason && reason !== "completed" && reason !== "end_turn";

const ends: Record<string, string> = {
  interrupted: "Stopped",
  cancelled: "Stopped",
  limited: "Usage limit reached",
  max_tokens: "Stopped at its length limit",
  error: "Ended with an error",
};

export function endWords(reason: string): string {
  const words = reason.replaceAll("_", " ");
  return ends[reason] ?? words.charAt(0).toUpperCase() + words.slice(1);
}

function draws(r: Row, inThread: boolean, held: { has: (id: string) => boolean }): boolean {
  switch (r.type) {
    case "tool":
    case "thought":
      return false;
    case "started":
    case "artifact":
      return inThread;
    case "thread":
      return !inThread;
    case "approval":
      return r.approval.status === "pending";
    case "question":
      return r.question.state !== "open" || held.has(r.question.id);
    case "turnEnd":
      return ended(r.reason);
    // That a thread failed stands on its own page and in the lists. In the chat the coordinator says what it means.
    case "finished":
      return inThread
        ? (!!r.summary && r.failed) || r.outputs.length > 0
        : !r.failed && (!!r.summary || r.outputs.length > 0);
    case "calls":
      return inThread || r.entries.some((e) => e.kind === "call");
    default:
      return true;
  }
}

/** The card at a failed thread's end says why it failed, so the line over it does not say it too. */
export function saidOnce(items: Item[], thread?: ThreadVm | null): Item[] {
  if (thread?.state !== "failed" || !thread.reason) return items;
  return items.map((it) =>
    it.type === "finished" && it.failed && it.summary === thread.reason ? { ...it, summary: "" } : it,
  );
}

const isRow = (r: Row): r is Exclude<Row, { type: "thread" }> => r.type !== "thread";

export function rowsOf(
  items: Item[],
  inThread: boolean,
  held: { has: (id: string) => boolean } = new Set(),
): FeedRow[] {
  const out: FeedRow[] = [];
  let at = -1;
  const drawn = fold(items, inThread).filter((r) => draws(r, inThread, held));
  for (const r of inThread ? drawn.filter(isRow) : hang(drawn)) {
    const from = startOf(r);
    if (at < 0 ? !inThread : from - at > GAP)
      out.push({ type: "time", id: `time:${keyOf(r)}`, of: keyOf(r), tsMs: from });
    at = Math.max(at, endOf(r));
    out.push(r);
  }
  return out;
}

/** Everything that stands in a row, by its id. */
export const idsOf = (r: FeedRow): string[] =>
  r.type === "time" ? [r.id] : [keyOf(r), r.id, ...linesOf(r).map((l) => l.id)];

/** How much there is to read in a feed. The arrow says New by it, so a turn that only ended is nothing new. */
export function sizeOf(items: Item[], inThread: boolean): number {
  return rowsOf(items, inThread).reduce((n, r) => n + (r.type === "time" ? 0 : readsOf(r)), 0);
}

export function sameSpeaker(prev: FeedRow | undefined, r: FeedRow): boolean {
  if (prev?.type !== "message" || r.type !== "message" || prev.author !== r.author) return false;
  return r.author === "thread" && prev.thread === r.thread;
}
