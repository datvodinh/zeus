import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, threadView, threadVm } from "../../test/vm.ts";
import { workIn, workOf } from "./doing.ts";
import { type Is, lineOf, stateOf } from "./state.ts";
import { ThreadRow } from "./ThreadRow.tsx";
import { ThreadsButton } from "./ThreadsButton.tsx";
import { ThreadTag } from "./ThreadTag.tsx";

type Over = Parameters<typeof threadVm>[0];

test.each([
  [{ active: true }, "busy", "Working"],
  [{ active: true, latest: "Reading app.ts" }, "busy", "Reading app.ts"],
  [{ active: true, latest: "x", planTotal: 3, planStep: "Write the tests" }, "busy", "Write the tests"],
  [{}, "waits", "Starting"],
  [{ state: "needs_you", latest: "Ready to push" }, "asks", "Ready to push"],
  [{ state: "needs_you", signIn: "l1", reason: "Sign in to Codex", latest: "x" }, "asks", "Sign in to Codex"],
  [{ state: "needs_you" }, "asks", "Waits for you"],
  [{ state: "paused", reason: "Out of budget", latest: "x" }, "paused", "Out of budget"],
  [{ state: "paused" }, "paused", "Paused"],
  [{ state: "failed", reason: "The machine went away", latest: "x" }, "failed", "The machine went away"],
  [{ state: "failed", latest: "x" }, "failed", "Failed"],
  [{ rested: true, scheduleLabel: "Every day at 08:00", latest: "x" }, "done", "Every day at 08:00"],
  [{ state: "review_ready" }, "done", "Ready for review"],
  [{ state: "done", latest: "Opened a pull request" }, "done", "Opened a pull request"],
  [{ state: "done" }, "done", "Done"],
] as [Over, Is, string][])("%o is %s and reads %j", (over, is, line) => {
  const t = threadVm(over);
  expect(stateOf(t)).toBe(is);
  expect(lineOf(t)).toBe(line);
});

test("a question it asked in the chat makes a thread wait for you, a failure stays a failure", () => {
  expect(stateOf(threadVm({ active: true }), true)).toBe("asks");
  expect(stateOf(threadVm({ state: "failed" }), true)).toBe("failed");
});

test.each([
  ["Read app.ts", "read"],
  ["Searching the docs", "search"],
  ["Rewriting the intro", "write"],
  ["Pushing the branch", "send"],
  ["Waiting for the build", "wait"],
  ["Clicking Continue", "screen"],
  ["Planning the change", "think"],
  ["go test ./...", "run"],
])("%j is the work %s", (words, want) => {
  expect(workIn(words)).toBe(want);
});

test("a thread with no words yet is thinking, and a plan's step says more than its last line", () => {
  expect(workOf(threadVm())).toBe("think");
  expect(workOf(threadVm({ latest: "Reading app.ts", planTotal: 2, planStep: "Write the tests" }))).toBe(
    "write",
  );
});

const glass = () => screen.queryByTestId("glass")?.dataset.mood;

describe("a thread's row", () => {
  test.each([
    [{ active: true, latest: "Reading app.ts" }, "read"],
    [{}, "queue"],
    [{ state: "needs_you" }, "ask"],
    [{ state: "done", updatedMs: 1 }, undefined],
    [{ state: "paused" }, undefined],
  ] as [Over, string | undefined][])("%o shows Glass as %s, or the time", (over, mood) => {
    renderScreen(<ThreadRow t={threadVm(over)} />);
    expect(glass()).toBe(mood);
  });

  test("in the chat that already asks, the row keeps its time", () => {
    renderScreen(<ThreadRow t={threadVm({ state: "needs_you", updatedMs: 1 })} inChat />);
    expect(glass()).toBeUndefined();
  });

  test("a thread that drives an app shows its screen once a picture came", () => {
    const client = new FakeClient();
    client.threads.set("t1", threadView({ screen: { run: "r1", live: true } as never }));
    renderScreen(<ThreadRow t={threadVm({ active: true })} />, { client });
    expect(glass()).toBe("think");
    const url = "data:image/jpeg;base64,AAAA";
    act(() => client.pushFrame({ run: "r1", url, width: 1280, height: 800, frame: 1 }));
    expect(glass()).toBeUndefined();
    expect(screen.getByRole("img", { name: "Using an app" }).querySelector("img")?.src).toBe(url);
  });

  test("it opens the thread", async () => {
    renderScreen(<ThreadRow t={threadVm()} />);
    await userEvent.click(screen.getByTestId("thread-card"));
    expect(location.pathname).toBe("/t/t1");
  });
});

test("the Threads button counts the ones at work, by name and by number", () => {
  const client = new FakeClient();
  const threads = [threadVm({ active: true }), threadVm({ id: "t2", state: "done" })];
  client.chats.set("p1", chatView({ project: "p1", threads }));
  renderScreen(
    <>
      <ThreadsButton project="p1" />
      <ThreadsButton project="p2" />
    </>,
    { client },
  );
  expect(screen.getByRole("button", { name: "Threads, 1 at work" }).textContent).toBe("1");
  expect(screen.getByRole("button", { name: "Threads" }).textContent).toBe("");
});

test("a tag names the thread by its own title once it is known", async () => {
  renderScreen(
    <ThreadTag id="t9" title="the login fix" thread={threadVm({ title: "Fix the login page" })} />,
  );
  const tag = screen.getByTestId("thread-tag");
  expect(tag.textContent).toBe("Fix the login page");
  await userEvent.click(tag);
  expect(location.pathname).toBe("/t/t9");
});
