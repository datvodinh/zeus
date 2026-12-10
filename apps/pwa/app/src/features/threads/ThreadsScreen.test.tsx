import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, questionVm, threadVm } from "../../test/vm.ts";
import { ThreadsScreen } from "./ThreadsScreen.tsx";

afterEach(() => {
  vi.useRealTimers();
});

function show(chat: Parameters<typeof chatView>[0]): FakeClient {
  const c = new FakeClient();
  c.chats.set("p1", chatView(chat));
  return renderScreen(<ThreadsScreen project="p1" />, { client: c });
}

const cards = () => screen.getAllByTestId("thread-card");
const labels = () =>
  [...screen.getByTestId("threads-grid").querySelectorAll(".ovlabel")].map((l) => l.textContent);

test("a loaded project with no threads says so", () => {
  show({});
  expect(screen.getByTestId("threads-empty").textContent).toContain("No threads yet");
});

test("nothing is said while the chat has not loaded", () => {
  show({ loaded: false });
  expect(screen.queryByTestId("threads-empty")).toBeNull();
});

test("threads are grouped Needs you, Working, Done with counts, newest first in each", () => {
  show({
    threads: [
      threadVm({ id: "w1", title: "Old work", state: "working", updatedMs: 10 }),
      threadVm({ id: "w2", title: "New work", state: "working", updatedMs: 20 }),
      threadVm({ id: "p", title: "Paused one", state: "paused", updatedMs: 5 }),
      threadVm({ id: "n", title: "Asks", state: "needs_you", reason: "Needs a token", updatedMs: 1 }),
      threadVm({ id: "f", title: "Broke", state: "failed", updatedMs: 2 }),
      threadVm({ id: "d", title: "Shipped", state: "done", latest: "Merged it", updatedMs: 3 }),
      threadVm({ id: "r", title: "Ready", state: "review_ready", updatedMs: 4 }),
    ],
  });
  expect(labels()).toEqual(["Needs you · 2", "Working · 3", "Done · 2"]);
  expect(cards().map((c) => c.querySelector("b")?.textContent)).toEqual([
    "Broke",
    "Asks",
    "New work",
    "Old work",
    "Paused one",
    "Ready",
    "Shipped",
  ]);
  expect(cards()[0]?.querySelector(".ovline")?.textContent).toBe("Failed");
  expect(cards()[1]?.querySelector(".ovline")?.textContent).toBe("Needs a token");
  expect(cards()[1]?.querySelector(".ovline")?.className).toContain("strong");
  expect(cards()[6]?.querySelector(".ovline")?.textContent).toBe("Merged it");
  expect(cards()[5]?.querySelector(".ovline")?.textContent).toBe("Review ready");
});

test("a thread with an open question needs you and shows the question; policy asks to allow", () => {
  show({
    threads: [
      threadVm({ id: "a", title: "Agent asks", state: "working", updatedMs: 2 }),
      threadVm({ id: "b", title: "Policy asks", state: "done", updatedMs: 1 }),
      threadVm({ id: "c", title: "Answered", state: "working", updatedMs: 0 }),
    ],
    items: [
      { type: "question", id: "q1", tsMs: 0, question: questionVm({ id: "q1", thread: "a" }) },
      {
        type: "question",
        id: "q2",
        tsMs: 0,
        question: questionVm({
          id: "q2",
          thread: "b",
          from: "policy",
          items: [{ prompt: "git push", header: "", options: [], recommended: -1, multi: false }],
        }),
      },
      {
        type: "question",
        id: "q3",
        tsMs: 0,
        question: questionVm({ id: "q3", thread: "c", state: "answered" }),
      },
    ],
  });
  expect(labels()).toEqual(["Needs you · 2", "Working · 1"]);
  expect(cards().map((c) => c.querySelector(".ovline")?.textContent)).toEqual([
    "Which database?",
    "Allow “git push”?",
    "Working",
  ]);
});

test("a working row with a plan leads its line with the count in mono and the step; one without shows its line", () => {
  show({
    threads: [
      threadVm({
        id: "a",
        state: "working",
        latest: "Ran tests",
        planNow: 2,
        planTotal: 5,
        planStep: "Prepare refunds",
        updatedMs: 2,
      }),
      threadVm({ id: "b", state: "working", latest: "Reading the logs", updatedMs: 1 }),
    ],
  });
  const lines = cards().map((c) => c.querySelector(".ovline"));
  expect(lines.map((l) => l?.textContent)).toEqual(["2/5 · Prepare refunds", "Reading the logs"]);
  expect(lines[0]?.querySelector(".mono")?.textContent).toBe("2/5");
  expect(lines[1]?.querySelector(".mono")).toBeNull();
});

test("Done shows the latest five until more is asked for", async () => {
  show({
    threads: Array.from({ length: 8 }, (_, i) =>
      threadVm({ id: `d${i}`, title: `Done ${i}`, state: "done", updatedMs: i }),
    ),
  });
  expect(cards().map((c) => c.querySelector("b")?.textContent)).toEqual([
    "Done 7",
    "Done 6",
    "Done 5",
    "Done 4",
    "Done 3",
  ]);
  const more = screen.getByTestId("overview-more-done");
  expect(more.textContent).toBe("3 more");
  await userEvent.click(more);
  expect(cards()).toHaveLength(8);
  expect(screen.queryByTestId("overview-more-done")).toBeNull();
});

test("exactly five done threads show no more button", () => {
  show({
    threads: Array.from({ length: 5 }, (_, i) => threadVm({ id: `d${i}`, state: "done", updatedMs: i })),
  });
  expect(screen.queryByTestId("overview-more-done")).toBeNull();
});

const at = (d: Date) => d.getTime();

test("a row shows the time today, the weekday within a week, the date before, and nothing without one", () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  const now = new Date(2026, 5, 17, 15, 30);
  vi.setSystemTime(now);
  show({
    threads: [
      threadVm({ id: "a", state: "working", updatedMs: at(new Date(2026, 5, 17, 9, 5)) }),
      threadVm({ id: "b", state: "working", updatedMs: at(new Date(2026, 5, 15, 9, 5)) }),
      threadVm({ id: "c", state: "working", updatedMs: at(new Date(2026, 4, 2, 9, 5)) }),
      threadVm({ id: "d", state: "working", updatedMs: 0 }),
    ],
  });
  const old = new Date(2026, 4, 2);
  expect(cards().map((c) => c.querySelector(".ovtime")?.textContent)).toEqual([
    "09:05",
    new Date(2026, 5, 15).toLocaleDateString([], { weekday: "short" }),
    old.toLocaleDateString([], { month: "short", day: "numeric" }),
    "",
  ]);
});

test("a row opens its thread, the tabs switch to Schedules and Close returns to the chat", async () => {
  const user = userEvent.setup();
  show({ threads: [threadVm({ id: "t9", title: "Open me" })] });
  await user.click(screen.getByRole("button", { name: /Open me/ }));
  expect(location.pathname).toBe("/t/t9");
  await user.click(screen.getByRole("tab", { name: "Schedules" }));
  expect(location.pathname).toBe("/p/p1/schedules");
  expect(
    within(screen.getByRole("tablist")).getByRole("tab", { name: "Threads" }).getAttribute("aria-selected"),
  ).toBe("true");
  await user.click(screen.getByRole("button", { name: "Close" }));
  expect(location.pathname).toBe("/p/p1");
});

test("on a phone the plus opens the empty New thread page", async () => {
  const user = userEvent.setup();
  show({});
  await user.click(screen.getByRole("button", { name: "New thread" }));
  expect(location.pathname).toBe("/p/p1/threads/new");
});

test("the list follows the chat stream", async () => {
  const c = show({});
  c.chats.set("p1", chatView({ threads: [threadVm({ title: "Just started" })] }));
  c.emit("chat:p1");
  await screen.findByText("Just started");
  expect(c.watched.has("chat:p1")).toBe(true);
});
