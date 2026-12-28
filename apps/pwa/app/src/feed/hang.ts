import type { Item, ThreadVm } from "@app/client";
import type { CallsRow, Row } from "./calls/group.ts";

type Said = Extract<Item, { type: "message" }>;

/** A line on a curve in a project's chat: a thread that was started, or what the coordinator told one. */
export type Line =
  | { type: "started"; id: string; tsMs: number; thread: ThreadVm }
  | Extract<Item, { type: "relay" }>;

/** Lines nobody said anything about. */
export interface LinesRow {
  type: "lines";
  id: string;
  tsMs: number;
  lines: Line[];
}

/** Words, and what hangs under the coordinator's. Where the lines were there first, `came` is the id their row had. */
export interface SaidRow extends Said {
  lines?: Line[];
  came?: string;
}

export type HungRow = Exclude<Row, { type: "thread" | "message" }> | SaidRow | LinesRow;

/** How long a turn of the coordinator may take between two things it does. */
export const NEAR = 600_000;

const lineOf = (r: Row): Line | null => {
  if (r.type === "thread") return { type: "started", id: r.id, tsMs: r.tsMs, thread: r.thread };
  return r.type === "relay" ? r : null;
};

/** A schedule starts its threads itself, and nobody says anything about them. */
const hangs = (l: Line | undefined): l is Line => !!l && !(l.type === "started" && l.thread.scheduleLabel);

const near = (was: number, now: number) => now - was <= NEAR;

export const linesOf = (r: HungRow): Line[] => ("lines" in r && r.lines) || [];

/** What a row is known by for as long as it stands: words that join a line take the place of its row. */
export const keyOf = (r: HungRow): string => ("came" in r && r.came) || r.id;
/** When the first thing in it happened, and the last. */
export const startOf = (r: HungRow): number => Math.min(r.tsMs, linesOf(r)[0]?.tsMs ?? r.tsMs);
export const endOf = (r: HungRow): number => Math.max(r.tsMs, linesOf(r).at(-1)?.tsMs ?? 0);
/** How much there is to read in it. */
export const readsOf = (r: HungRow): number => {
  if (r.type === "calls") return r.entries.length;
  return linesOf(r).length + (r.type === "lines" ? 0 : 1);
};

/** The rows of a chat, with each line under the words of the coordinator it belongs to: those right before it, or the
 *  next ones. The coordinator starts a thread first and writes about it after, so a line stands alone until then. */
export function hang(rows: Row[]): HungRow[] {
  const out: HungRow[] = [];
  for (const r of rows) {
    const line = lineOf(r);
    if (line) hangLine(out, line);
    else if (r.type === "calls") putSteps(out, r);
    else if (r.type === "message") putWords(out, r);
    else if (r.type !== "thread") out.push(r);
  }
  return out;
}

function hangLine(out: HungRow[], line: Line) {
  const at = out.at(-1)?.type === "calls" ? out.length - 2 : out.length - 1;
  const words = out[at];
  if (
    words?.type === "message" &&
    words.author === "coordinator" &&
    hangs(line) &&
    near(endOf(words), line.tsMs)
  ) {
    out[at] = { ...words, lines: [...(words.lines ?? []), line] };
    return;
  }
  const last = out.at(-1);
  if (last?.type === "lines" && hangs(last.lines[0]) === hangs(line) && near(endOf(last), line.tsMs))
    out[out.length - 1] = { ...last, lines: [...last.lines, line] };
  else out.push({ type: "lines", id: line.id, tsMs: line.tsMs, lines: [line] });
}

/** Steps go over a line that waits for the words about it, so these come right above it. */
function putSteps(out: HungRow[], r: CallsRow) {
  const last = out.at(-1);
  const at = last?.type === "lines" && hangs(last.lines[0]) ? out.length - 1 : out.length;
  const before = out[at - 1];
  if (before?.type === "calls") out[at - 1] = { ...before, entries: [...before.entries, ...r.entries] };
  else out.splice(at, 0, r);
}

function putWords(out: HungRow[], r: Said) {
  const last = out.at(-1);
  if (
    r.author !== "coordinator" ||
    last?.type !== "lines" ||
    !hangs(last.lines[0]) ||
    !near(endOf(last), r.tsMs)
  )
    out.push(r);
  else out[out.length - 1] = { ...r, lines: last.lines, came: last.id };
}
