import type { Item } from "@app/client";
import * as fc from "fast-check";
import { expect, test } from "vitest";
import { item, messageItem, relayItem, toolItem } from "../test/feedItems.ts";
import { threadVm } from "../test/vm.ts";
import { fold } from "./calls/group.ts";
import { type HungRow, hang, keyOf, type Line, NEAR } from "./hang.ts";

const kinds: ((id: string) => Item)[] = [
  () => messageItem(),
  () => messageItem({ author: "human" }),
  () => messageItem({ author: "thread", thread: "t1" }),
  () => toolItem({ native: "Bash" }),
  () => item("quiet", { text: "Paused" }),
  () => relayItem({ thread: "t1" }),
  (id) => item("thread", { thread: threadVm({ id }) }),
  (id) => item("thread", { thread: threadVm({ id, scheduleLabel: "Every day" }) }),
];
const isLine = (it: Item) => it.type === "thread" || it.type === "relay";
const linesOf = (r: HungRow): Line[] => ("lines" in r && r.lines) || [];
const held = (r: HungRow) =>
  r.type === "calls" ? r.entries.map((e) => e.id) : r.type === "lines" ? [] : [r.id];

const words = (all: { type: string; id: string }[]) => all.flatMap((r) => (r.type === "message" ? r.id : []));

const feeds = fc
  .array(fc.record({ kind: fc.nat({ max: kinds.length - 1 }), after: fc.nat({ max: 2 * NEAR }) }), {
    maxLength: 14,
  })
  .map((all) => {
    let tsMs = 0;
    return all.map(({ kind, after }, i) => {
      tsMs += after;
      return { ...(kinds[kind] as (id: string) => Item)(`t${i}`), id: `i${i}`, tsMs };
    });
  });

test("every line and every row is there once, in the order they came, and only the coordinator's words carry lines", () => {
  fc.assert(
    fc.property(feeds, (items) => {
      const rows = hang(fold(items, false));
      expect(rows.flatMap(linesOf).map((l) => l.id)).toEqual(items.filter(isLine).map((it) => it.id));
      expect(rows.flatMap(held).toSorted()).toEqual(
        items.flatMap((it) => (isLine(it) ? [] : it.id)).toSorted(),
      );
      expect(words(rows)).toEqual(words(items));
      for (const r of rows) {
        if (r.type !== "message" || !r.lines) continue;
        expect(r.author).toBe("coordinator");
        expect(r.lines.some((l) => l.type === "started" && l.thread.scheduleLabel)).toBe(false);
      }
    }),
  );
});

// A row that gave up its key would go and come again: the thread's line would leave the page as the words about it come.
test("no row that stands goes away for what comes after it", () => {
  fc.assert(
    fc.property(feeds, (items) => {
      const keys = (n: number) => hang(fold(items.slice(0, n), false)).map(keyOf);
      for (let n = 1; n <= items.length; n++) expect(keys(n)).toEqual(expect.arrayContaining(keys(n - 1)));
    }),
  );
});
