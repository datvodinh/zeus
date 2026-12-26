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
import { type ChatIs, chatNow, inHand, lastTurn, threadNow } from "./now.ts";

const running = (over: Parameters<typeof toolItem>[0] = {}) => toolItem({ status: "in_progress", ...over });
const words = (n: { mood: string; item: string; words: string }) => [n.mood, n.item, n.words];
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

const is = (over: Partial<ChatIs> = {}) =>
  chatNow({ items: [], working: true, asks: true, offline: true, failed: true, listens: true, ...over }).mood;

describe("the last line of a chat", () => {
  test("what matters more comes first", () => {
    expect(is()).toBe("offline");
    expect(is({ offline: false })).toBe("listen");
    expect(is({ offline: false, listens: false })).toBe("error");
    expect(is({ offline: false, listens: false, failed: false })).toBe("ask");
    const rest = { offline: false, listens: false, failed: false, asks: false };
    expect(is(rest)).toBe("think");
    expect(is({ ...rest, working: false })).toBe("ready");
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
    ["asking", { state: "needs_you" as const }, ["ask", "", ""]],
    [
      "waiting for a sign-in",
      { state: "needs_you" as const, signIn: "l1", reason: "Sign in to Codex on Studio" },
      ["ask", "", "Sign in to Codex on Studio"],
    ],
    [
      "waiting for a sign-in it does not explain",
      { state: "needs_you" as const, signIn: "l1" },
      ["ask", "", "Waits for you to sign in"],
    ],
    ["paused by you", { state: "paused" as const, reason: "Paused by you" }, ["sleep", "", "Paused"]],
    [
      "paused by a limit",
      { state: "paused" as const, reason: "At its limit" },
      ["sleep", "", "At its limit"],
    ],
    ["failed", { state: "failed" as const, reason: "It broke" }, ["error", "", ""]],
    ["ready for review", { state: "review_ready" as const }, ["ready", "", "Ready for review"]],
    ["done", { state: "done" as const }, ["ready", "", "Done"]],
  ])("%s", (_, over, want) => {
    expect(now(over)).toEqual(want);
  });

  test("before its first step it waits for a machine, then starts", () => {
    expect(now({})).toEqual(["queue", "mug", "Waiting for a machine"]);
    expect(now({}, { runs: [{ ...run, startedMs: 0, endedMs: 0 }] })).toEqual(["queue", "mug", "Starting"]);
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
    expect(now({ state: "done" }, { items })).toEqual(["ready", "", "Done in 4 min"]);
  });

  test("its question open in the chat beside it, it only says the last thing it did", () => {
    const beside = threadNow(threadView(), threadVm({ latest: "Ran the tests" }), true, true);
    expect(words(beside)).toEqual(["ready", "", "Ran the tests"]);
  });
});
