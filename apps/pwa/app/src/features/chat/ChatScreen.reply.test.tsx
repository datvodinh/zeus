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
