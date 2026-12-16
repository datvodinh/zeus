import type { Item } from "@app/client";

export type Tool = Extract<Item, { type: "tool" }>;

/** One thing in a group of calls: a tool call with the hosts it reached first, or a thought between calls. */
export type Entry =
  | { kind: "call"; id: string; tsMs: number; tool: Tool; hosts: string[] }
  | { kind: "thought"; id: string; tsMs: number; text: string; ms: number | null };

/** A run of calls a feed draws as one line. */
export interface CallsRow {
  type: "calls";
  id: string;
  tsMs: number;
  entries: Entry[];
}

export type Row = Item | CallsRow;

const reached = "Reached ";

/** The agent's own bookkeeping is no row of a feed: its checklist, outputs and messages show elsewhere, and looking
 * up its own tools (ToolSearch) is not work. What it does on a screen is work. */
export const bookkeeping = (t: Tool) =>
  t.native === "ToolSearch" ||
  (t.native.startsWith("mcp__agent__") && !t.native.startsWith("mcp__agent__computer_"));

const hostOf = (it: Item) =>
  it.type === "quiet" && it.id.startsWith("host:") && it.text.startsWith(reached)
    ? it.text.slice(reached.length)
    : "";

/** A feed's rows: calls in a row fold into one group. In a thread the thoughts between them join the group and
 * a host a call reached becomes a note on that call; the chat keeps both as items, since it draws no calls. */
export function fold(items: Item[], inThread: boolean): Row[] {
  const out: Row[] = [];
  const open = () => {
    const last = out.at(-1);
    return last?.type === "calls" ? last : undefined;
  };
  const add = (e: Entry) => {
    const g = open();
    if (g) g.entries.push(e);
    else out.push({ type: "calls", id: `calls:${e.id}`, tsMs: e.tsMs, entries: [e] });
  };
  items.forEach((it, i) => {
    if (it.type === "tool") {
      if (!bookkeeping(it)) add({ kind: "call", id: it.id, tsMs: it.tsMs, tool: it, hosts: [] });
      return;
    }
    if (inThread && it.type === "thought") {
      const next = items[i + 1];
      const ms = next ? Math.max(1000, next.tsMs - it.tsMs) : null;
      add({ kind: "thought", id: it.id, tsMs: it.tsMs, text: it.text, ms });
      return;
    }
    const host = inThread ? hostOf(it) : "";
    const call = host ? open()?.entries.findLast((e) => e.kind === "call") : undefined;
    if (call?.kind === "call") call.hosts.push(host);
    else out.push(it);
  });
  return out;
}

export const toolsOf = (row: CallsRow): Tool[] =>
  row.entries.flatMap((e) => (e.kind === "call" ? [e.tool] : []));
