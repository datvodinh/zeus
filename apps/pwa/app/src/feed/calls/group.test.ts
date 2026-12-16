import { describe, expect, test } from "vitest";
import { agentItem, item, toolItem } from "../../test/feedItems.ts";
import { type CallsRow, fold, toolsOf } from "./group.ts";

const thought = (text: string, tsMs = 0) => ({ ...item("thought", { text }), tsMs });
const host = (name: string) => ({ ...item("quiet", { text: `Reached ${name}` }), id: `host:t1:${name}` });
const calls = (rows: ReturnType<typeof fold>) => rows.filter((r): r is CallsRow => r.type === "calls");
const kinds = (r: CallsRow) => r.entries.map((e) => e.kind);

describe("in a thread", () => {
  test("calls in a row are one group, and words between them start another", () => {
    const rows = fold([toolItem(), toolItem(), agentItem("then"), toolItem()], true);
    expect(rows.map((r) => r.type)).toEqual(["calls", "agent", "calls"]);
    expect(calls(rows).map((r) => r.entries.length)).toEqual([2, 1]);
  });

  test("a group is named after its first call and keeps that name as it grows", () => {
    const first = toolItem();
    const one = calls(fold([first], true))[0];
    const two = calls(fold([first, toolItem()], true))[0];
    expect(one?.id).toBe(`calls:${first.id}`);
    expect(two?.id).toBe(one?.id);
  });

  test("a thought between calls joins the group, with how long it took", () => {
    const rows = fold([thought("why", 1000), { ...toolItem(), tsMs: 5000 }, thought("next", 6000)], true);
    const g = calls(rows)[0];
    expect(rows).toHaveLength(1);
    expect(kinds(g as CallsRow)).toEqual(["thought", "call", "thought"]);
    expect(g?.entries[0]).toMatchObject({ kind: "thought", text: "why", ms: 4000 });
  });

  test("a thought shorter than a second counts as one second, and the feed's last thought has no time yet", () => {
    const g = calls(fold([thought("a", 1000), thought("b", 1200)], true))[0];
    expect(g?.entries.map((e) => (e.kind === "thought" ? e.ms : 0))).toEqual([1000, null]);
  });

  test("the agent's bookkeeping calls are left out and do not split a group", () => {
    const rows = fold(
      [
        toolItem(),
        toolItem({ native: "mcp__agent__post_progress" }),
        toolItem(),
        toolItem({ native: "mcp__agent__react" }),
      ],
      true,
    );
    expect(rows).toHaveLength(1);
    expect(toolsOf(rows[0] as CallsRow)).toHaveLength(2);
  });

  test("the agent looking up its own tools is left out like its bookkeeping", () => {
    const rows = fold([toolItem(), toolItem({ native: "ToolSearch" }), toolItem()], true);
    expect(rows).toHaveLength(1);
    expect(toolsOf(rows[0] as CallsRow)).toHaveLength(2);
    expect(fold([toolItem({ native: "ToolSearch" })], true)).toHaveLength(0);
  });

  test("a computer action is a call like any other", () => {
    const rows = fold([toolItem({ native: "mcp__agent__computer_click", category: "computer" })], true);
    expect(calls(rows)).toHaveLength(1);
  });

  test("a host a call reached is a note on that call, not a line in the feed", () => {
    const run = toolItem({ native: "Bash" });
    const rows = fold([toolItem(), run, host("registry.npmjs.org"), host("github.com"), toolItem()], true);
    expect(rows).toHaveLength(1);
    const g = rows[0] as CallsRow;
    expect(g.entries.map((e) => (e.kind === "call" ? e.hosts : []))).toEqual([
      [],
      ["registry.npmjs.org", "github.com"],
      [],
    ]);
  });

  test("a host reached with no call before it stays a quiet line", () => {
    const rows = fold([agentItem("hi"), host("example.com")], true);
    expect(rows.map((r) => r.type)).toEqual(["agent", "quiet"]);
  });

  test("any other quiet line ends the group", () => {
    const rows = fold([toolItem(), item("quiet", { text: "Moved to mac-studio" }), toolItem()], true);
    expect(rows.map((r) => r.type)).toEqual(["calls", "quiet", "calls"]);
  });
});

describe("in the chat", () => {
  test("calls fold, and thoughts and hosts stay items of their own", () => {
    const rows = fold([toolItem(), thought("why"), toolItem(), host("github.com")], false);
    expect(rows.map((r) => r.type)).toEqual(["calls", "thought", "calls", "quiet"]);
  });
});
