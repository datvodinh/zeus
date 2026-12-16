import type { Item } from "@app/client";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { ContextMenuHost } from "../../components/menu/ContextMenu.tsx";
import { actions } from "../../feed/actions/actions.ts";
import { keepDraft } from "../../lib/drafts.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView } from "../../test/vm.ts";
import { ChatScreen } from "./ChatScreen.tsx";

const msg = (id: string, author: string, text: string): Item => ({
  type: "message",
  id,
  tsMs: 1,
  author,
  authorName: "",
  text,
  threadRefs: [],
  approvalRefs: [],
  outputs: [],
  files: [],
  artifacts: [],
  thread: "",
  threadTitle: "",
});

function open(items: Item[]) {
  const c = new FakeClient();
  c.chats.set("p1", chatView({ items }));
  renderScreen(
    <>
      <ChatScreen project="p1" />
      <ContextMenuHost />
    </>,
    { client: c, projects: [project()] },
  );
  return { c };
}

const field = () => screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Message" });

afterEach(() => {
  actions.cancel();
  keepDraft("chat:p1", "");
});

test("Reply puts the message's first line in a card over the box, focuses it, and the send names the message", async () => {
  const { c } = open([
    msg("r1", "coordinator", "**Which** account for refunds?\nMore below"),
    msg("r2", "human", "Note 10"),
  ]);
  fireEvent.contextMenu(screen.getByText("Note 10"));
  await userEvent.click(screen.getByTestId("message-reply"));
  const card = screen.getByTestId("reply-chip");
  expect(card.textContent).toBe("Note 10");
  expect(screen.queryByText(/Replying to/)).toBeNull();
  expect(document.activeElement).toBe(field());
  await userEvent.type(field(), "and one more{Enter}");
  await waitFor(() =>
    expect(c.sentOf("chatSend")).toEqual([{ project: "p1", text: "and one more", replyTo: "r2" }]),
  );
  expect(screen.queryByTestId("reply-chip")).toBeNull();
});

test("the card's × or Escape lets the reply go", async () => {
  open([msg("r3", "coordinator", "Which account for refunds?")]);
  fireEvent.contextMenu(screen.getByText("Which account for refunds?"));
  await userEvent.click(screen.getByTestId("message-reply"));
  expect(screen.getByTestId("reply-chip").textContent).toBe("Which account for refunds?");
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByTestId("reply-chip")).toBeNull();
  fireEvent.contextMenu(screen.getByText("Which account for refunds?"));
  await userEvent.click(screen.getByTestId("message-reply"));
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByTestId("reply-chip")).toBeNull();
});

test("Edit fills the box with your words and saves them instead of sending", async () => {
  const { c } = open([msg("e1", "human", "ship it")]);
  fireEvent.contextMenu(screen.getByText("ship it"));
  await userEvent.click(screen.getByTestId("message-edit"));
  expect(screen.getByTestId("editing-chip").textContent).toBe("Editing");
  expect(field().value).toBe("ship it");
  await userEvent.type(field(), " now{Enter}");
  await waitFor(() =>
    expect(c.sentOf("messageEdit")).toEqual([{ stream: "chat:p1", message: "e1", text: "ship it now" }]),
  );
  expect(c.sentOf("chatSend")).toEqual([]);
});

test("what you typed stays in the chat's box when you leave and come back", async () => {
  open([]);
  await userEvent.type(field(), "half a thought");
  cleanup();
  open([]);
  expect(field().value).toBe("half a thought");
});

test("the scroll-to-bottom button waits out of sight until you are well up the chat", () => {
  open([msg("s1", "coordinator", "hello")]);
  const b = screen.getByTestId("scroll-to-bottom");
  expect(b.className).toBe("scrolldown glass");
  expect(b.getAttribute("aria-hidden")).toBe("true");
});
