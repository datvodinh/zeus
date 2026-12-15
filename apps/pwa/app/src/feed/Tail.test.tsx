import { render, screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";
import { agentItem, item, messageItem, relayItem, toolItem } from "../test/feedItems.ts";
import { questionVm, threadVm } from "../test/vm.ts";
import { FeedTail, presenceOf } from "./Tail.tsx";

const working = threadVm({ state: "working", active: true });

describe("in a thread", () => {
  test("a thread that needs you waits for you, whatever came last", () => {
    expect(presenceOf([agentItem("hi")], threadVm({ state: "needs_you", active: true }), false)).toEqual({
      mode: "ask",
      label: "Waiting for you",
    });
  });

  test.each([
    ["between turns", threadVm({ state: "working", active: false })],
    ["done", threadVm({ state: "done", active: true })],
    ["paused", threadVm({ state: "paused", active: false })],
  ])("a thread that is %s shows nothing", (_, t) => {
    expect(presenceOf([toolItem({ status: "in_progress" })], t, true)).toBeNull();
  });

  test.each([["pending"], ["in_progress"]])(
    "a %s call shows nothing here: its own line names it",
    (status) => {
      expect(
        presenceOf([toolItem({ status, title: "Run tests", native: "Bash" })], working, false),
      ).toBeNull();
      const click = toolItem({ status, native: "mcp__agent__computer_click", category: "computer" });
      expect(presenceOf([click], working, false)).toBeNull();
    },
  );

  test("a running bookkeeping tool of the agent is only thinking", () => {
    const t = toolItem({ status: "in_progress", native: "mcp__agent__checklist", title: "Checklist" });
    expect(presenceOf([t], working, false)).toEqual({ mode: "think", label: "" });
  });

  test("a finished step, or nothing yet, is thinking", () => {
    expect(presenceOf([toolItem({ status: "completed" })], working, false)).toEqual({
      mode: "think",
      label: "",
    });
    expect(presenceOf([], working, false)).toEqual({ mode: "think", label: "" });
  });

  test("a message on its way says where it goes", () => {
    expect(presenceOf([relayItem()], working, false)?.label).toBe("To the coordinator");
    expect(presenceOf([relayItem({ thread: "t2", threadTitle: "Fix currency" })], working, false)).toEqual({
      mode: "send",
      label: "To Fix currency",
    });
    expect(presenceOf([relayItem({ thread: "t2" })], working, false)?.label).toBe("To the thread");
  });

  test("words arriving are their own sign; a coordinator message in a thread is not", () => {
    expect(presenceOf([agentItem("typing")], working, false)).toBeNull();
    expect(presenceOf([messageItem({ author: "coordinator" })], working, false)?.mode).toBe("think");
  });
});

describe("in the chat", () => {
  test("an open question last, with the coordinator quiet, waits for you", () => {
    const q = item("question", { question: questionVm({ state: "open" }) });
    expect(presenceOf([q], undefined, false)?.mode).toBe("ask");
    expect(presenceOf([q], undefined, true)?.mode).toBe("think");
  });

  test("an answered question, or one that is not last, shows nothing while quiet", () => {
    const answered = item("question", { question: questionVm({ state: "answered" }) });
    const open = item("question", { question: questionVm({ state: "open" }) });
    expect(presenceOf([answered], undefined, false)).toBeNull();
    expect(presenceOf([open, agentItem("x")], undefined, false)).toBeNull();
  });

  test("a running step is named, by its title or the tool's own name: the chat draws no calls", () => {
    expect(
      presenceOf([toolItem({ status: "pending", title: "Run tests", native: "Bash" })], undefined, true),
    ).toEqual({
      mode: "tool",
      label: "Run tests",
    });
    expect(presenceOf([toolItem({ status: "in_progress", native: "Grep" })], undefined, true)?.label).toBe(
      "Grep",
    );
  });

  test("the coordinator working is thinking until its words arrive", () => {
    expect(presenceOf([], undefined, true)).toEqual({ mode: "think", label: "" });
    expect(presenceOf([messageItem({ author: "human" })], undefined, true)?.mode).toBe("think");
    expect(presenceOf([messageItem({ author: "coordinator" })], undefined, true)).toBeNull();
  });
});

test("FeedTail draws the bubble with its label, and nothing when there is no presence", () => {
  const { rerender } = render(
    <FeedTail items={[toolItem({ status: "pending", title: "Run tests" })]} working />,
  );
  const bubble = screen.getByRole("status");
  expect(bubble.dataset.mode).toBe("tool");
  expect(bubble.textContent).toBe("Run tests");
  rerender(<FeedTail items={[]} working={false} />);
  expect(screen.queryByRole("status")).toBeNull();
});
