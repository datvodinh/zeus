import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { closeMenu } from "../../components/menu/menu.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { item } from "../../test/feedItems.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, questionVm, threadVm } from "../../test/vm.ts";
import { ThreadsScreen } from "./ThreadsScreen.tsx";

afterEach(() => {
  closeMenu();
  vi.useRealTimers();
});

function show(chat: Parameters<typeof chatView>[0]): FakeClient {
  const c = new FakeClient();
  c.chats.set("p1", chatView(chat));
  return renderScreen(<ThreadsScreen project="p1" />, { client: c });
}

const ask = (state: "open" | "answered", thread: string) =>
  item("question", { question: questionVm({ id: thread, thread, state }) });
const done = (id: string, at?: Date) => threadVm({ id, state: "done", updatedMs: at?.getTime() ?? 0 });

const rows = () => screen.getAllByTestId("thread-card");
const names = () => rows().map((r) => r.querySelector(".t-strong")?.textContent);

test("what needs you comes first, then what broke, the work and the pauses, then Done, newest first in each", () => {
  show({
    threads: [
      threadVm({ id: "w1", title: "Old work", active: true, updatedMs: 10 }),
      threadVm({ id: "w2", title: "New work", updatedMs: 20 }),
      threadVm({ id: "p", title: "Paused one", state: "paused", updatedMs: 5 }),
      threadVm({ id: "n", title: "Needs a token", state: "needs_you", updatedMs: 1 }),
      threadVm({ id: "a", title: "Asks", active: true, updatedMs: 0 }),
      threadVm({ id: "b", title: "Was answered", active: true, updatedMs: 0 }),
      threadVm({ id: "f", title: "Broke", state: "failed", updatedMs: 2 }),
      threadVm({ id: "d", title: "Shipped", state: "done", updatedMs: 3 }),
      threadVm({ id: "r", title: "Ready", state: "review_ready", updatedMs: 4 }),
    ],
    items: [ask("open", "a"), ask("answered", "b")],
  });
  expect(names()).toEqual([
    "Needs a token",
    "Asks",
    "Broke",
    "New work",
    "Old work",
    "Was answered",
    "Paused one",
    "Ready",
    "Shipped",
  ]);
  const [head] = screen.getAllByRole("heading");
  expect(head?.nextElementSibling).toBe(rows()[7]);
});

test("a long list of finished threads shows the latest until you ask for all", async () => {
  show({
    threads: Array.from({ length: 23 }, (_, i) =>
      threadVm({ id: `d${i}`, title: `Done ${i}`, state: "done", updatedMs: i }),
    ),
  });
  expect(rows()).toHaveLength(20);
  expect(names()[0]).toBe("Done 22");
  expect(screen.queryByRole("heading")).toBeNull();
  await userEvent.click(screen.getByTestId("overview-more-done"));
  expect(rows()).toHaveLength(23);
  expect(screen.queryByTestId("overview-more-done")).toBeNull();
});

test("a finished thread says the time today, the weekday this week, then the date, and nothing without one", () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date(2026, 5, 17, 15, 30));
  show({
    threads: [
      done("a", new Date(2026, 5, 17, 9, 5)),
      done("b", new Date(2026, 5, 15, 9, 5)),
      done("c", new Date(2026, 4, 2, 9, 5)),
      done("d"),
    ],
  });
  expect(rows().map((r) => r.querySelector(".r")?.textContent)).toEqual(["9:05", "Mon", "May 2", ""]);
});

test("a right click on a row offers what the thread can do", async () => {
  const c = show({ threads: [threadVm({ id: "w1", title: "Old work" })] });
  fireEvent.contextMenu(rows()[0] as HTMLElement);
  expect(screen.getAllByRole("menuitem").map((m) => m.textContent)).toEqual(["Open", "Resolve", "Stop"]);
  await userEvent.click(screen.getByTestId("hold-stop-thread"));
  expect(c.sentOf("threadAct")).toEqual([{ thread: "w1", action: "stop" }]);
});

test("a project with no threads says so", () => {
  show({ threads: [] });
  expect(screen.getByTestId("threads-empty").textContent).toContain("No threads yet");
});
