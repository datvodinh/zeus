import { describe, expect, test } from "vitest";
import {
  agentItem,
  item,
  messageItem,
  relayItem,
  startedItem,
  toolItem,
  youItem,
} from "../test/feedItems.ts";
import { threadView, threadVm } from "../test/vm.ts";
import { type ChatIs, chatNow, inHand, lastTurn, type Now, threadNow } from "./now.ts";

const running = (over: Parameters<typeof toolItem>[0] = {}) => toolItem({ status: "in_progress", ...over });
const words = (n: Now) => [n.mood ?? "", n.item, n.words];
const to = (over: Parameters<typeof relayItem>[0]) => inHand([relayItem(over)]).words;

describe("what is in hand", () => {
  test.each([
    ["nothing yet", [], ["think", "", "Thinking"]],
    ["words arriving", [agentItem("So")], ["write", "pencil", "Writing"]],
    ["the coordinator's words", [messageItem({ text: "So" })], ["write", "pencil", "Writing"]],
    ["a message of yours", [messageItem({ author: "human", text: "go" })], ["think", "", "Thinking"]],
    [
      "a command",
      [running({ native: "Bash", title: "Run the tests" })],
      ["work", "laptop", "Running the tests"],
    ],
    ["a read", [running({ category: "read", title: "Read a.ts" })], ["read", "books", "Reading a.ts"]],
    [
      "a click",
      [running({ category: "computer", title: "Click Save" })],
      ["screen", "gamepad", "Clicking Save"],
    ],
    ["a tool it names itself", [running({ native: "linear" })], ["work", "laptop", "linear"]],
    ["a call that ended", [toolItem({ title: "Read a.ts" })], ["think", "", "Thinking"]],
    ["a step it only keeps its books with", [running({ native: "ToolSearch" })], ["think", "", "Thinking"]],
  ])("%s", (_, items, want) => {
    expect(words(inHand(items))).toEqual(want);
  });

  test("a message on its way says where it goes", () => {
    expect(to({})).toBe("To the coordinator");
    expect(to({ thread: "t2" })).toBe("To the thread");
    expect(to({ thread: "t2", threadTitle: "Fix currency" })).toBe("To Fix currency");
  });
});

const chat = (over: Partial<ChatIs> = {}) =>
  chatNow({ items: [], working: false, sends: false, listens: false, ...over });

describe("the last line of a chat", () => {
  const run = running({ native: "Bash", title: "Run the tests" });
  const yours = messageItem({ author: "human", text: "go" });

  test.each<[string, Partial<ChatIs>, string[]]>([
    ["at rest", {}, ["", "", ""]],
    ["at rest while you dictate", { listens: true }, ["", "", ""]],
    ["at work", { working: true, items: [run] }, ["work", "laptop", "Running the tests"]],
    [
      "at work while you dictate",
      { working: true, listens: true, items: [run] },
      ["listen", "", "Running the tests"],
    ],
    ["at work for less than a minute", { working: true, ms: 59_000 }, ["think", "", "Thinking"]],
    ["at work for longer", { working: true, ms: 8 * 60_000 }, ["think", "", "Thinking, 8 min"]],
    ["at rest after long work", { ms: 8 * 60_000 }, ["", "", ""]],
    [
      "your message is on its way",
      { sends: true, items: [messageItem({ text: "So" })] },
      ["think", "", "Thinking"],
    ],
  ])("%s", (_, over, want) => {
    expect(words(chat(over))).toEqual(want);
  });

  test("after the work its line stays a moment, longer while your message has no answer", () => {
    expect(chat().lingers).toBe(700);
    expect(chat({ items: [yours] }).lingers).toBe(4000);
  });
});

const now = (
  over: Parameters<typeof threadVm>[0],
  view: Parameters<typeof threadView>[0] = {},
  asks = false,
) => words(threadNow(threadView(view), threadVm(over), asks, false));

describe("the last line of a thread", () => {
  const run = { id: "r1", machine: "m1", machineName: "Studio", state: "running", harness: "", model: "" };

  test.each([
    ["at work", { active: true }, ["think", "", "Thinking"]],
    ["asking", { state: "needs_you" as const }, ["", "", ""]],
    [
      "waiting for a sign-in",
      { state: "needs_you" as const, signIn: "l1", reason: "Sign in to Codex on Studio" },
      ["", "", "Sign in to Codex on Studio"],
    ],
    [
      "waiting for a sign-in it does not explain",
      { state: "needs_you" as const, signIn: "l1" },
      ["", "", "Waits for you to sign in"],
    ],
    ["paused by you", { state: "paused" as const, reason: "Paused by you" }, ["", "", "Paused"]],
    ["paused by a limit", { state: "paused" as const, reason: "At its limit" }, ["", "", "At its limit"]],
    ["failed", { state: "failed" as const, reason: "It broke" }, ["", "", ""]],
    ["ready for review", { state: "review_ready" as const }, ["", "", "Ready for review"]],
    ["done", { state: "done" as const }, ["", "", "Done"]],
  ])("%s", (_, over, want) => {
    expect(now(over)).toEqual(want);
  });

  test("before its first step it waits for a machine, then starts", () => {
    expect(now({})).toEqual(["", "", "Waiting for a machine"]);
    expect(now({}, { runs: [{ ...run, startedMs: 0, endedMs: 0 }] })).toEqual(["", "", "Starting"]);
  });

  test("a finished one says how long its last turn took", () => {
    const items = [
      { ...startedItem(), tsMs: 0 },
      { ...item("turnEnd", { reason: "" }), tsMs: 9000 },
      { ...youItem({ text: "again" }), tsMs: 100_000 },
      { ...item("turnEnd", { reason: "" }), tsMs: 340_000 },
    ];
    expect(lastTurn(items)).toBe(240_000);
    expect(lastTurn(items.slice(0, 1))).toBe(0);
    expect(now({ state: "done" }, { items })).toEqual(["", "", "Done in 4 min"]);
  });

  test("its question open in the chat beside it, it only says the last thing it did", () => {
    const beside = threadNow(threadView(), threadVm({ latest: "Ran the tests" }), true, true);
    expect(words(beside)).toEqual(["", "", "Ran the tests"]);
  });
});
