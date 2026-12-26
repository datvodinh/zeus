import { describe, expect, test } from "vitest";
import { agentItem, item, messageItem, outputVm, startedItem, toolItem } from "../test/feedItems.ts";
import { approvalVm, artifactVm, questionVm, threadVm } from "../test/vm.ts";
import { endWords, rowsOf, saidOnce, sameSpeaker, sizeOf } from "./rows.ts";

const HOUR = 3_600_000;
const types = (rows: { type: string }[]) => rows.map((r) => r.type);
const started = (id: string, tsMs = 1) => ({
  ...item("thread", { thread: threadVm({ id }) }),
  id: `card:${id}`,
  tsMs,
});

test("a chat opens with its time and says it again after an hour of quiet; a thread only after the quiet", () => {
  const items = [
    { ...agentItem("one"), tsMs: HOUR },
    { ...agentItem("two"), tsMs: 2 * HOUR },
    { ...agentItem("three"), tsMs: 3 * HOUR + 1 },
  ];
  expect(types(rowsOf(items, false))).toEqual(["time", "agent", "agent", "time", "agent"]);
  expect(types(rowsOf(items, true))).toEqual(["agent", "agent", "time", "agent"]);
});

test("threads started one after another stand in one card, words between them open another", () => {
  const rows = rowsOf([started("a"), started("b"), { ...agentItem("and"), tsMs: 2 }, started("c", 3)], false);
  expect(types(rows)).toEqual(["time", "threads", "agent", "threads"]);
  expect(rows.flatMap((r) => (r.type === "threads" ? [r.threads.map((t) => t.id)] : []))).toEqual([
    ["a", "b"],
    ["c"],
  ]);
});

test("a feed is as large as what it draws: each thread and each step counts, its times and a turn's end do not", () => {
  const items = [agentItem("one"), started("a"), started("b"), toolItem(), toolItem()];
  expect(sizeOf(items, false)).toBe(5);
  expect(sizeOf([...items, item("turnEnd", { reason: "end_turn" })], false)).toBe(5);
  expect(sizeOf([...items, toolItem({ native: "ToolSearch" })], false)).toBe(5);
  expect(sizeOf(items, true)).toBe(3);
});

const finished = (over: object) => item("finished", { summary: "Done", failed: false, outputs: [], ...over });

describe("what a chat and a thread draw", () => {
  const thought = item("thought", { text: "hm" });

  test.each([
    ["the start of a thread", startedItem({ brief: "Fix it" }), false, true],
    ["an artifact it published", item("artifact", { artifact: artifactVm() }), false, true],
    ["a thread it started", started("a"), true, false],
    ["a thought alone", thought, false, true],
    ["a command", toolItem({ native: "Bash" }), true, true],
    ["a pending approval", item("approval", { approval: approvalVm() }), true, true],
    ["a decided approval", item("approval", { approval: approvalVm({ status: "approved" }) }), false, false],
    ["an open question", item("question", { question: questionVm() }), false, false],
    ["an answered question", item("question", { question: questionVm({ state: "answered" }) }), true, true],
    ["a turn that ended well", item("turnEnd", { reason: "end_turn" }), false, false],
    ["a turn that was cut off", item("turnEnd", { reason: "max_tokens" }), true, true],
    ["the words of a finished thread", finished({}), true, false],
    ["the words of a failed thread", finished({ failed: true }), true, true],
    ["what a finished thread made", finished({ summary: "", outputs: [outputVm()] }), true, true],
    ["a finished thread with neither", finished({ summary: "" }), false, false],
  ])("%s", (_, it, inChat, inThread) => {
    const drawn = (thread: boolean) => rowsOf([it], thread).some((r) => r.type !== "time");
    expect([drawn(false), drawn(true)]).toEqual([inChat, inThread]);
  });

  test("a question you answered a moment ago stands in the feed while Undo is there", () => {
    const q = item("question", { question: questionVm({ id: "q9" }) });
    expect(types(rowsOf([q], true, new Set(["q9"])))).toEqual(["question"]);
  });
});

test.each([
  ["while its card says the same", { state: "failed", reason: "The disk is full" }, []],
  ["once it failed again for another reason", { state: "failed", reason: "No network" }, ["finished"]],
  ["once it runs again", { state: "working", reason: "" }, ["finished"]],
] as const)("why a thread failed, %s", (_, over, drawn) => {
  const why = finished({ summary: "The disk is full", failed: true });
  expect(types(rowsOf(saidOnce([why], threadVm(over)), true))).toEqual(drawn);
});

test.each([
  ["interrupted", "Stopped"],
  ["cancelled", "Stopped"],
  ["limited", "Usage limit reached"],
  ["max_tokens", "Stopped at its length limit"],
  ["error", "Ended with an error"],
  ["max_turn_requests", "Max turn requests"],
])("a turn that ended with %s says %s", (reason, words) => {
  expect(endWords(reason)).toBe(words);
});

const post = (thread: string) => messageItem({ author: "thread", thread });

test("a speaker is named once in a row, and only a thread's posts run on", () => {
  expect(sameSpeaker(post("t7"), post("t7"))).toBe(true);
  expect(sameSpeaker(post("t7"), post("t8"))).toBe(false);
  expect(sameSpeaker(messageItem(), messageItem())).toBe(false);
  expect(sameSpeaker(undefined, post("t7"))).toBe(false);
});
