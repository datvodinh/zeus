import type { MarksVm } from "@app/client";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { ContextMenuHost } from "../../components/menu/ContextMenu.tsx";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { agentItem, messageItem, youItem } from "../../test/feedItems.ts";
import { wrapper } from "../../test/render.tsx";
import { threadVm } from "../../test/vm.ts";
import { Feed } from "../Feed.tsx";
import { actions } from "./actions.ts";
import { ForwardHost } from "./ForwardSheet.tsx";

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

const r = (emoji: string, by: string) => ({ emoji, by, thread: "", threadTitle: "" });

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(items: Parameters<typeof Feed>[0]["items"], client = new FakeClient()) {
  const { Wrap } = wrapper({ client });
  render(
    <>
      <Feed items={items} stream="chat:p1" project="p1" />
      <ContextMenuHost />
      <ForwardHost />
      <Toasts />
    </>,
    { wrapper: Wrap },
  );
  return client;
}

const items = () =>
  within(screen.getByTestId("message-menu"))
    .getAllByRole("menuitem")
    .map((b) => b.textContent);

afterEach(() => {
  actions.cancel();
  actions.forward(null);
  vi.useRealTimers();
});

describe("the message menu", () => {
  test("a right-click on your message opens the reactions, Reply, Copy, Forward, Edit and Delete", () => {
    show([messageItem({ author: "human", text: "ship it" })]);
    fireEvent.contextMenu(screen.getByTestId("you-message"), { clientX: 40, clientY: 40 });
    expect(items()).toEqual(["👍", "❤️", "⚠️", "🎉", "👀", "Reply", "Copy", "Forward", "Edit", "Delete"]);
  });

  test("the coordinator's words have no Edit, and an agent's line in a thread opens the same menu", () => {
    show([messageItem({ text: "on it" }), agentItem("reading the code")]);
    fireEvent.contextMenu(screen.getByText("on it"));
    expect(items()).not.toContain("Edit");
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByTestId("message-menu")).toBeNull();
    fireEvent.contextMenu(screen.getByText("reading the code"));
    expect(items()).toContain("Reply");
  });

  test("a reaction is sent at once and closes the menu; one you gave is taken back", async () => {
    const c = show([
      messageItem({
        id: "m1",
        text: "on it",
        marks: marks({ reactions: [{ emoji: "👍", by: "human", thread: "", threadTitle: "" }] }),
      }),
    ]);
    fireEvent.contextMenu(screen.getByText("on it"));
    await userEvent.click(screen.getByRole("menuitem", { name: "🎉" }));
    expect(screen.queryByTestId("message-menu")).toBeNull();
    fireEvent.contextMenu(screen.getByText("on it"));
    await userEvent.click(screen.getByRole("menuitem", { name: "👍" }));
    expect(c.sentOf("messageReact")).toEqual([
      { stream: "chat:p1", message: "m1", emoji: "🎉", on: true },
      { stream: "chat:p1", message: "m1", emoji: "👍", on: false },
    ]);
  });

  test("reactions show under the message, a count above one, yours lighter; tapping yours takes it back", async () => {
    const c = show([
      messageItem({
        id: "m1",
        text: "on it",
        marks: marks({ reactions: [r("👀", "thread"), r("👍", "human"), r("👍", "coordinator")] }),
      }),
    ]);
    const chips = screen.getAllByTestId("reaction");
    expect(chips.map((b) => b.textContent)).toEqual(["👍2", "👀"]);
    expect(chips[0]?.className).toBe("react mine");
    await userEvent.click(chips[0] as HTMLElement);
    expect(c.sentOf("messageReact")).toEqual([{ stream: "chat:p1", message: "m1", emoji: "👍", on: false }]);
  });

  test("an edited, forwarded reply says so", () => {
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
    ]);
    expect(screen.getByTestId("quoted-reply").textContent).toBe("Fix currency which account?");
    expect(screen.getByTestId("message-marks").textContent).toBe("Edited·Forwarded to Fix currency");
  });

  test("Delete leaves Deleted · Undo for five seconds; Undo brings it back, otherwise the delete is sent", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const c = show([
      messageItem({ id: "d1", author: "human", text: "oops" }),
      messageItem({ id: "d2", author: "human", text: "keep" }),
    ]);
    fireEvent.contextMenu(screen.getByText("keep"));
    fireEvent.click(screen.getByTestId("message-delete"));
    fireEvent.click(screen.getByTestId("undo-delete"));
    expect(screen.getByText("keep")).toBeTruthy();
    fireEvent.contextMenu(screen.getByText("oops"));
    fireEvent.click(screen.getByTestId("message-delete"));
    expect(screen.queryByText("oops")).toBeNull();
    expect(screen.getByTestId("deleted-message").textContent).toBe("Deleted·Undo");
    await act(() => vi.advanceTimersByTimeAsync(5000));
    expect(c.sentOf("messageDelete")).toEqual([{ stream: "chat:p1", message: "d1" }]);
    await waitFor(() => expect(screen.queryByTestId("deleted-message")).toBeNull());
  });

  test("a message the server marks deleted leaves the feed", () => {
    show([youItem({ text: "gone", marks: marks({ deleted: true }) }), youItem({ text: "here" })]);
    expect(screen.queryByText("gone")).toBeNull();
    expect(screen.getByText("here")).toBeTruthy();
  });

  test("Forward lists New thread and the project's threads, and sends to the one picked", async () => {
    const c = new FakeClient();
    c.chats.set("p1", {
      ...c.core.chat("p1"),
      threads: [threadVm({ id: "t1", title: "Fix currency", state: "working" })],
    });
    show([messageItem({ id: "m5", text: "on it" })], c);
    fireEvent.contextMenu(screen.getByText("on it"));
    await userEvent.click(screen.getByTestId("message-forward"));
    expect(screen.getByRole("dialog", { name: "Forward to" })).toBeTruthy();
    await userEvent.click(screen.getByText("Fix currency"));
    expect(c.sentOf("messageForward")).toEqual([
      { stream: "chat:p1", message: "m5", thread: "t1", new: false },
    ]);
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
