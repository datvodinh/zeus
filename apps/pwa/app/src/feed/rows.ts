import type { Item, ThreadVm } from "@app/client";
import { type CallsRow, fold, type Row } from "./calls/group.ts";

export interface ThreadsRow {
  type: "threads";
  id: string;
  tsMs: number;
  threads: ThreadVm[];
}

export interface TimeRow {
  type: "time";
  id: string;
  of: string;
  tsMs: number;
}

export type FeedRow = Exclude<Item, { type: "thread" }> | CallsRow | ThreadsRow | TimeRow;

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
    case "finished":
      return (!!r.summary && (r.failed || !inThread)) || r.outputs.length > 0;
    case "calls":
      return inThread || r.entries.some((e) => e.kind === "call");
    default:
      return true;
  }
}

/** A failed thread's card says why it failed, so the line over it does not say it too. */
export function saidOnce(items: Item[], thread?: ThreadVm | null): Item[] {
  if (thread?.state !== "failed" || !thread.reason) return items;
  return items.map((it) =>
    it.type === "finished" && it.failed && it.summary === thread.reason ? { ...it, summary: "" } : it,
  );
}

export function rowsOf(
  items: Item[],
  inThread: boolean,
  held: { has: (id: string) => boolean } = new Set(),
): FeedRow[] {
  const out: FeedRow[] = [];
  let at = -1;
  for (const r of fold(items, inThread)) {
    if (!draws(r, inThread, held)) continue;
    if (at < 0 ? !inThread : r.tsMs - at > GAP)
      out.push({ type: "time", id: `time:${r.id}`, of: r.id, tsMs: r.tsMs });
    at = Math.max(at, r.tsMs);
    if (r.type !== "thread") {
      out.push(r);
      continue;
    }
    const last = out.at(-1);
    if (last?.type === "threads") last.threads.push(r.thread);
    else out.push({ type: "threads", id: r.id, tsMs: r.tsMs, threads: [r.thread] });
  }
  return out;
}

/** How much there is to read in a feed. The arrow says New by it, so a turn that only ended is nothing new. */
export function sizeOf(items: Item[], inThread: boolean): number {
  return rowsOf(items, inThread).reduce((n, r) => {
    if (r.type === "time") return n;
    if (r.type === "calls") return n + r.entries.length;
    return n + (r.type === "threads" ? r.threads.length : 1);
  }, 0);
}

export function sameSpeaker(prev: FeedRow | undefined, r: FeedRow): boolean {
  if (prev?.type !== "message" || r.type !== "message" || prev.author !== r.author) return false;
  return r.author === "thread" && prev.thread === r.thread;
}
