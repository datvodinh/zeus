import type { MarksVm } from "@app/client";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { closeMenu } from "../../components/menu/menu.ts";
import { clearLater } from "../../lib/later.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { showFeed as show } from "../../test/feed.tsx";
import { messageItem } from "../../test/feedItems.ts";
import { threadVm } from "../../test/vm.ts";
import { actions, firstLine } from "./actions.ts";

const marks = (over: Partial<MarksVm> = {}): MarksVm => ({
  reactions: [],
  editedMs: 0,
  deleted: false,
  replyMessage: "",
  replyAuthor: "",
  replyName: "",
  replyExcerpt: "",
  forwardedTo: "",
  forwardedToTitle: "",
  forwardedFrom: "",
  forwardedFromTitle: "",
  ...over,
});

const thumb = { emoji: "👍", by: "human", thread: "", threadTitle: "" };

afterEach(() => {
  clearLater();
  actions.cancel();
  actions.forward(null);
  closeMenu();
  vi.useRealTimers();
});

const hold = (text: string) => fireEvent.contextMenu(screen.getByText(text));

test("a reaction is sent at once and closes the menu; one you gave is taken back", async () => {
  const c = show([messageItem({ id: "m1", text: "on it", marks: marks({ reactions: [thumb] }) })]);
  hold("on it");
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: "🎉" }));
  expect(screen.queryByTestId("message-menu")).toBeNull();
  await userEvent.click(screen.getByTestId("reaction"));
  expect(c.sentOf("messageReact")).toEqual([
    { stream: "chat:p1", message: "m1", emoji: "🎉", on: true },
    { stream: "chat:p1", message: "m1", emoji: "👍", on: false },
  ]);
});

test("reactions are counted, and one only others gave does nothing", async () => {
  const other = { ...thumb, by: "agent" };
  const c = show([messageItem({ text: "on it", marks: marks({ reactions: [other, other] }) })]);
  expect(screen.getByTestId("reaction").textContent).toBe("👍 2");
  await userEvent.click(screen.getByTestId("reaction"));
  expect(c.sent).toEqual([]);
});

test("a reply names what it answers; an edited message sent on says both and goes there", async () => {
  show([
    messageItem({
      author: "human",
      text: "yes",
      marks: marks({
        editedMs: 1,
        forwardedTo: "t9",
        forwardedToTitle: "Fix currency",
        replyMessage: "m0",
        replyAuthor: "thread",
        replyName: "Fix currency",
        replyExcerpt: "which account?",
      }),
    }),
    messageItem({ text: "ok", marks: marks({ forwardedFrom: "chat:p1" }) }),
  ]);
  expect(screen.getByTestId("quoted-reply").textContent).toBe("Fix currency: which account?");
  expect(screen.getAllByTestId("message-marks").map((m) => m.textContent)).toEqual([
    "Edited, forwarded to Fix currency",
    "Forwarded from the project’s chat",
  ]);
  await userEvent.click(screen.getByTestId("forwarded-to"));
  expect(location.pathname).toBe("/t/t9");
});

test("a deleted message can be brought back for five seconds, then the delete is sent", async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  const c = show([
    messageItem({ id: "d1", author: "human", text: "oops" }),
    messageItem({ id: "d2", author: "human", text: "keep" }),
  ]);
  hold("keep");
  fireEvent.click(screen.getByTestId("message-delete"));
  fireEvent.click(screen.getByTestId("undo-delete"));
  expect(screen.getByText("keep")).toBeTruthy();
  hold("oops");
  fireEvent.click(screen.getByTestId("message-delete"));
  expect(screen.queryByText("oops")).toBeNull();
  expect(screen.getByTestId("deleted-message").textContent).toBe("Deleted Undo");
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(c.sentOf("messageDelete")).toEqual([{ stream: "chat:p1", message: "d1" }]);
  await waitFor(() => expect(screen.queryByTestId("deleted-message")).toBeNull());
  expect(screen.queryByText("oops")).toBeNull();
});

test("a delete that still waits is sent when the page goes away; one the broker refuses comes back", async () => {
  const client = new FakeClient().fail("messageDelete", "gone", "It was sent on");
  show([messageItem({ id: "d3", author: "human", text: "oops" })], { client });
  hold("oops");
  fireEvent.click(screen.getByTestId("message-delete"));
  fireEvent(window, new Event("pagehide"));
  expect(client.sentOf("messageDelete")).toEqual([{ stream: "chat:p1", message: "d3" }]);
  expect(await screen.findByText("oops")).toBeTruthy();
  expect(screen.getByTestId("said").textContent).toBe("It was sent on");
});

test("Forward To lists the project's threads, the finished ones apart, and sends to the one picked", async () => {
  const client = new FakeClient();
  const done = Array.from({ length: 5 }, (_, i) =>
    threadVm({ id: `d${i}`, title: `Old ${i}`, state: "done", updatedMs: i }),
  );
  client.chats.set("p1", {
    ...client.core.chat("p1"),
    threads: [threadVm({ id: "t1", title: "Fix currency" }), ...done],
  });
  show([messageItem({ id: "m5", text: "on it" })], { client });
  hold("on it");
  await userEvent.click(screen.getByTestId("message-forward"));
  const sheet = within(screen.getByRole("dialog", { name: "Forward To" }));
  expect(sheet.getAllByTestId("forward-thread")).toHaveLength(4);
  await userEvent.click(sheet.getByText("2 more"));
  expect(sheet.getAllByTestId("forward-thread")).toHaveLength(6);
  await userEvent.click(sheet.getByText("Fix currency"));
  expect(client.sentOf("messageForward")).toEqual([
    { stream: "chat:p1", message: "m5", thread: "t1", new: false },
  ]);
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Forwarded"));
});

test("on the desk a message has its own tools; a phone keeps the hold", async () => {
  const c = show([messageItem({ id: "m1", text: "on it" })], { wide: true });
  const bar = screen.getByRole("toolbar", { name: "Message actions" });
  expect(
    within(bar)
      .getAllByRole("button")
      .map((b) => b.getAttribute("aria-label")),
  ).toEqual(["React", "Reply", "Copy", "More"]);
  await userEvent.click(screen.getByTestId("hover-react"));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: "🎉" }));
  expect(c.sentOf("messageReact")).toEqual([{ stream: "chat:p1", message: "m1", emoji: "🎉", on: true }]);
  await userEvent.click(screen.getByTestId("hover-more"));
  expect(screen.getByTestId("message-reply")).toBeTruthy();
});

test("a phone draws no tools on a message", () => {
  show([messageItem({ text: "on it" })]);
  expect(screen.queryByTestId("message-actions")).toBeNull();
});

test.each([
  ["\n\n# Plan\nmore", "Plan"],
  ["> see [the page](https://x.y/z) and `code`", "see the page and code"],
  ["", ""],
])("the first line of %j is %j", (text, want) => {
  expect(firstLine(text)).toBe(want);
});
