import { expect, test } from "vitest";
import { toolItem } from "../../test/feedItems.ts";
import type { Entry, Tool } from "./group.ts";
import { runsOf } from "./runs.ts";

const idle = { inTurn: false, blocked: false };

const call = (category: string, over: Partial<Tool> = {}): Entry => {
  const tool = toolItem({ category, native: category, ...over });
  return { kind: "call", id: tool.id, tsMs: 0, tool, hosts: [] };
};
const thought: Entry = { kind: "thought", id: "t", tsMs: 0, text: "", ms: 4000 };

const sizes = (entries: Entry[], live = idle) => {
  const runs = runsOf(entries, live);
  expect(runs.flat()).toEqual(entries);
  return runs.map((r) => r.length);
};

test("steps of one kind in a row are one line, and another kind starts its own", () => {
  expect(sizes([call("read"), call("read"), call("read")])).toEqual([3]);
  expect(sizes([call("read"), call("read"), call("execute"), call("read")])).toEqual([2, 1, 1]);
  expect(sizes([])).toEqual([]);
});

test("a failed step stands alone and ends the run before it", () => {
  const run = call("execute");
  expect(sizes([run, run, call("execute", { exitCode: 1 }), run, run])).toEqual([2, 1, 2]);
});

test("a step at work stands alone until the turn is over", () => {
  const steps = [call("execute"), call("execute"), call("execute", { status: "in_progress" })];
  expect(sizes(steps, { inTurn: true, blocked: false })).toEqual([2, 1]);
  expect(sizes(steps)).toEqual([3]);
});

test("every step at a computer stands alone for its picture", () => {
  expect(sizes([call("computer"), call("computer")])).toEqual([1, 1]);
});

test("a thought stands alone and ends the run before it", () => {
  expect(sizes([call("read"), thought, thought, call("read"), call("read")])).toEqual([1, 1, 1, 2]);
});
