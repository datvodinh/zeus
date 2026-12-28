import { act, fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { closeMenu } from "../../components/menu/menu.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { item } from "../../test/feedItems.ts";
import { file, lists } from "../../test/files.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView, questionVm, threadView, threadVm } from "../../test/vm.ts";
import { ThreadsScreen } from "./ThreadsScreen.tsx";
import { fitting } from "./useFits.ts";

afterEach(() => {
  closeMenu();
  vi.useRealTimers();
});

function show(chat: Parameters<typeof chatView>[0], c = new FakeClient(), wide = false): FakeClient {
  c.chats.set("p1", chatView(chat));
  return renderScreen(<ThreadsScreen project="p1" />, { client: c, wide });
}

const ask = (state: "open" | "answered", thread: string) =>
  item("question", { question: questionVm({ id: thread, thread, state }) });
const done = (id: string, at?: Date) => threadVm({ id, state: "done", updatedMs: at?.getTime() ?? 0 });

const rows = () => screen.getAllByTestId("thread-card");
const names = () => rows().map((r) => r.querySelector(".t-strong")?.textContent);

const listed = () => {
  const all = screen.getByTestId("threads-grid").querySelectorAll(".sec, .t-strong");
  return [...all].map((n) => n.textContent);
};

test("three groups with their counts: what needs you, the work, then what is done, newest first in each", () => {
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
  expect(listed()).toEqual([
    "Needs you3",
    "Broke",
    "Needs a token",
    "Asks",
    "Working4",
    "New work",
    "Old work",
    "Paused one",
    "Was answered",
    "Done2",
    "Ready",
    "Shipped",
  ]);
});

test("a long list of finished threads shows the latest five until you ask for all", async () => {
  show({
    threads: Array.from({ length: 23 }, (_, i) =>
      threadVm({ id: `d${i}`, title: `Done ${i}`, state: "done", updatedMs: i }),
    ),
  });
  expect(names()).toEqual(["Done 22", "Done 21", "Done 20", "Done 19", "Done 18"]);
  const more = screen.getByTestId("overview-more-done");
  expect(more.textContent).toBe("18 more");
  await userEvent.click(more);
  expect(rows()).toHaveLength(23);
  expect(screen.queryByTestId("overview-more-done")).toBeNull();
});

test("a thread shows what it made: its artifacts, then its files, and each opens", async () => {
  const by = { kind: "thread", threadId: "w1" };
  const c = lists(new FakeClient(), () => [
    file("outputs/refunds.csv", { by }),
    file("outputs/other.md", { by: { kind: "thread", threadId: "w2" } }),
    file("memory/rules.md", { by }),
  ]);
  show(
    {
      threads: [threadVm({ id: "w1", title: "Check refunds" })],
      artifacts: [artifactVm({ thread: "w1" }), artifactVm({ name: "x", thread: "w9" })],
    },
    c,
  );
  await screen.findByRole("button", { name: "refunds.csv" });
  expect(screen.getAllByTestId("thread-made").map((m) => m.textContent)).toEqual(["Q4 plan", "refunds.csv"]);
  await userEvent.click(screen.getByText("Q4 plan"));
  expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
});

function drives(wide: boolean) {
  const c = new FakeClient();
  c.threads.set("w1", threadView({ screen: { run: "r1", live: true } as never }));
  show({ threads: [threadVm({ id: "w1", active: true })] }, c, wide);
  expect(c.screens()).toEqual(["r1"]);
  return { c, row: within(rows()[0] as HTMLElement) };
}

test("a thread that drives an app shows its screen under the row, which opens the thread", async () => {
  const { row } = drives(false);
  expect(row.getByTestId("glass")).toBeTruthy();
  await userEvent.click(screen.getByTestId("thread-picture"));
  expect(location.pathname).toBe("/t/w1");
});

test("in a pane its screen is small, in the row itself, in the place of its face", () => {
  const { c, row } = drives(true);
  expect(row.getByTestId("glass")).toBeTruthy();
  act(() =>
    c.pushFrame({ run: "r1", url: "data:image/jpeg;base64,AAAA", width: 1280, height: 800, frame: 1 }),
  );
  expect(row.getByRole("img", { name: "Using an app" })).toBeTruthy();
  expect([row.queryByTestId("glass"), screen.queryByTestId("thread-picture")]).toEqual([null, null]);
});

test.each([
  [[60, 60, 60], 300, 3],
  [[60, 60, 60], 190, 2],
  [[60, 60, 60], 100, 1],
  [[400], 100, 1],
  [[], 100, 0],
])("chips of %j in a room of %d leave place for %d", (widths, room, want) => {
  expect(fitting(widths, room)).toBe(want);
});

test("where more was made than the chips there are, the last chip leaves room for the count", () => {
  expect(fitting([60, 60], 140, 2)).toBe(2);
  expect(fitting([60, 60], 140, 5)).toBe(1);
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
  expect(screen.getAllByRole("menuitem").map((m) => m.textContent)).toEqual(["Open", "Mark as Done", "Stop"]);
  await userEvent.click(screen.getByTestId("hold-stop-thread"));
  expect(c.sentOf("threadAct")).toEqual([{ thread: "w1", action: "stop" }]);
});

test("a project with no threads says so", () => {
  show({ threads: [] });
  expect(screen.getByTestId("threads-empty").textContent).toContain("No threads yet");
});
