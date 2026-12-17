import type { FileSearchResult } from "@app/protocol";
import { expect, test } from "vitest";
import { project } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { searchHits } from "./hits.ts";

const projects = Array.from({ length: 6 }, (_, i) => project({ id: `p${i}`, name: `Shop ${i}` }));
const msg = (id: string, text: string, tsMs: number) =>
  ({ type: "message", id, tsMs, author: "coordinator", authorName: "", text }) as never;

test("each kind keeps a few: four projects, six threads, six messages, six files", () => {
  const threads = Array.from({ length: 9 }, (_, i) =>
    threadVm({ id: `t${i}`, title: `Shop task ${i}`, updatedMs: i }),
  );
  const chats = [
    chatView({ project: "p0", items: Array.from({ length: 9 }, (_, i) => msg(`m${i}`, `shop ${i}`, i)) }),
  ];
  const files = {
    names: Array.from({ length: 4 }, (_, i) => ({
      project: "p0",
      path: `shop${i}.md`,
      name: `shop${i}.md`,
      kind: "file",
      size: 1n,
    })),
    lines: Array.from({ length: 4 }, (_, i) => ({
      project: "p0",
      path: `a${i}.md`,
      line: i,
      snippet: "shop",
      ranges: [],
    })),
  } as unknown as FileSearchResult;
  const g = searchHits("SHOP", { projects, threads, chats, files });
  expect(g.map(([h, hits]) => [h, hits.length])).toEqual([
    ["Projects", 4],
    ["Threads", 6],
    ["Messages", 6],
    ["Files", 6],
  ]);
  expect(g[1]?.[1][0]?.title).toBe("Shop task 8");
  expect(g[2]?.[1][0]?.title).toBe("shop 8");
  expect(g[3]?.[1].map((h) => h.title)).toEqual([
    "shop0.md",
    "shop1.md",
    "shop2.md",
    "shop3.md",
    "a0.md",
    "a1.md",
  ]);
});

test("a thread is found by its goal too, and a group with no hit is left out", () => {
  const threads = [threadVm({ id: "t1", title: "Fix it", goal: "The refund total is wrong" })];
  const g = searchHits("refund", { projects, threads, chats: [], files: null });
  expect(g.map(([h]) => h)).toEqual(["Threads"]);
  expect(g[0]?.[1][0]).toMatchObject({ kind: "thread", to: "/t/t1" });
});

test("a message hit reads as plain text, not Markdown", () => {
  const chats = [chatView({ project: "p0", items: [msg("m1", "re-run [Shop build](thread:th_1)", 1)] })];
  const groups = searchHits("shop build", { projects: [], threads: [], chats, files: null });
  expect(groups.map(([head, hits]) => [head, hits.map((h) => h.title)])).toEqual([
    ["Messages", ["re-run Shop build"]],
  ]);
});
