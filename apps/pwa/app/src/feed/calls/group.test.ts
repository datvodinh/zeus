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

  test("a thought between calls joins the group, with how long it took", () => {
    const rows = fold([thought("why", 1000), { ...toolItem(), tsMs: 5000 }, thought("next", 6000)], true);
    const g = calls(rows)[0];
    expect(rows).toHaveLength(1);
    expect(kinds(g as CallsRow)).toEqual(["thought", "call", "thought"]);
    expect(g?.entries[0]).toMatchObject({ kind: "thought", text: "why", ms: 4000 });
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
});

const own = (name: string, status: string) => toolItem({ native: `mcp__coordinator__${name}`, status });

describe("in the chat", () => {
  test("thoughts stay out, and calls on both sides of one are one group", () => {
    const rows = fold([toolItem(), thought("why"), toolItem(), host("github.com")], false);
    expect(rows.map((r) => r.type)).toEqual(["calls"]);
    expect(kinds(rows[0] as CallsRow)).toEqual(["call", "call"]);
  });

  test.each(["start_thread", "message_thread"])(
    "what the chat draws itself is no step, unless it failed: %s",
    (name) => {
      const list = own("list_threads", "completed");
      expect(toolsOf(fold([own(name, "completed"), list], false)[0] as CallsRow)).toHaveLength(1);
      expect(fold([own(name, "completed")], false)).toEqual([]);
      expect(fold([own(name, "failed")], false)).toHaveLength(1);
    },
  );
});
