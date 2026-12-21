import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { ContextMenuHost } from "../../components/menu/ContextMenu.tsx";
import { closeMenu } from "../../components/menu/menu.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { messageItem } from "../../test/feedItems.ts";
import { wrapper } from "../../test/render.tsx";
import { Feed } from "../Feed.tsx";
import { actions } from "./actions.ts";

function show(wide: boolean) {
  const client = new FakeClient();
  const { Wrap } = wrapper({ client, wide });
  render(
    <>
      <Feed items={[messageItem({ id: "m1", text: "on it" })]} stream="chat:p1" project="p1" />
      <ContextMenuHost />
    </>,
    { wrapper: Wrap },
  );
  return client;
}

afterEach(() => {
  actions.cancel();
  closeMenu();
});

test("on the desk a message shows React, Reply, Copy and More, and each does what the menu does", async () => {
  const c = show(true);
  const bar = screen.getByRole("toolbar", { name: "Message actions" });
  expect([...bar.querySelectorAll("button")].map((b) => b.getAttribute("aria-label"))).toEqual([
    "React",
    "Reply",
    "Copy",
    "More",
  ]);
  await userEvent.click(screen.getByRole("button", { name: "React" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "🎉" }));
  expect(c.sentOf("messageReact")).toEqual([{ stream: "chat:p1", message: "m1", emoji: "🎉", on: true }]);
  await userEvent.click(screen.getByRole("button", { name: "More" }));
  expect(screen.getByTestId("message-menu")).toBeTruthy();
  await userEvent.click(screen.getByTestId("message-reply"));
  expect(screen.queryByTestId("message-menu")).toBeNull();
});

test("a phone keeps the hold: no actions are drawn on the message", () => {
  show(false);
  expect(screen.queryByRole("toolbar", { name: "Message actions" })).toBeNull();
});
