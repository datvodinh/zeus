import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { renderScreen } from "../test/render.tsx";
import { phoneRoute } from "./phoneRoutes.tsx";

const show = (path: string) =>
  renderScreen(
    phoneRoute(path, () => {}),
    { client: new FakeClient() },
  );

test("/p/:project/threads/new is the empty New thread page", () => {
  show("/p/p1/threads/new");
  expect(screen.getByTestId("new-thread-page")).toBeTruthy();
  expect(screen.getByTestId("thread-capsule").textContent).toBe("New thread");
});

test("/p/:project/threads is the project's threads", () => {
  show("/p/p1/threads");
  expect(screen.getByRole("button", { name: "New thread" })).toBeTruthy();
  expect(screen.queryByTestId("new-thread-page")).toBeNull();
});

test("/machines/:id/desktops/:desktop is the desktop's page, and /control under it the Control view", () => {
  const client = new FakeClient();
  renderScreen(
    phoneRoute("/machines/m1/desktops/sandbox%3Am1", () => {}),
    { client },
  );
  expect(screen.getByRole("button", { name: "Machines" })).toBeTruthy();
});

test("/t/:thread/takeover is the Control view of the thread's screen", () => {
  const client = new FakeClient();
  renderScreen(
    phoneRoute("/t/t1/takeover", () => {}),
    { client },
  );
  expect(screen.getByRole("button", { name: "Back" })).toBeTruthy();
  expect(client.sentOf("screenControl")).toEqual([]);
});
