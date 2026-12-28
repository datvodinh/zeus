import type { Item } from "@app/client";

export type Tool = Extract<Item, { type: "tool" }>;

export type Entry =
  | { kind: "call"; id: string; tsMs: number; tool: Tool; hosts: string[] }
  | { kind: "thought"; id: string; tsMs: number; text: string; ms: number | null };

export interface CallsRow {
  type: "calls";
  id: string;
  tsMs: number;
  entries: Entry[];
}

export type Row = Item | CallsRow;

const reached = "Reached ";

const drawnInChat =
  /^mcp__coordinator__((start|message)_thread|request_(decision|machine)|(post|forward)_message|react)$/;

export const bookkeeping = (t: Tool) =>
  t.native === "ToolSearch" ||
  (t.native.startsWith("mcp__agent__") && !t.native.startsWith("mcp__agent__computer_")) ||
  (t.status !== "failed" && drawnInChat.test(t.native));

const hostOf = (it: Item) =>
  it.type === "quiet" && it.id.startsWith("host:") && it.text.startsWith(reached)
    ? it.text.slice(reached.length)
    : "";

export function fold(items: Item[], thoughts: boolean): Row[] {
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
    if (it.type === "thought") {
      const next = items[i + 1];
      const ms = next ? Math.max(1000, next.tsMs - it.tsMs) : null;
      if (thoughts) add({ kind: "thought", id: it.id, tsMs: it.tsMs, text: it.text, ms });
      return;
    }
    const host = hostOf(it);
    const call = host ? open()?.entries.findLast((e) => e.kind === "call") : undefined;
    if (call?.kind === "call") call.hosts.push(host);
    else out.push(it);
  });
  return out;
}

export const toolIn = (e: Entry): Tool | undefined => (e.kind === "call" ? e.tool : undefined);

export const toolsOf = (row: CallsRow): Tool[] => row.entries.flatMap((e) => toolIn(e) ?? []);
