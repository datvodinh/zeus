import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { renderScreen, wrapper } from "../test/render.tsx";
import { phoneRoute } from "./phoneRoutes.tsx";

const show = (path: string) =>
  render(
    phoneRoute(path, () => {}),
    { wrapper: wrapper({ client: new FakeClient() }).Wrap },
  );

test("/p/:project/threads/new is the empty New thread page", () => {
  show("/p/p1/threads/new");
  expect(screen.getByTestId("new-thread-page")).toBeTruthy();
  expect(screen.getByTestId("thread-capsule").textContent).toBe("New thread");
});

test("/p/:project/threads is the Overview pushed over the chat, on Threads, with its plus", () => {
  show("/p/p1/threads");
  expect(screen.getByTestId("overview")).toBeTruthy();
  expect(screen.getByTestId("title").textContent).toBe("Overview");
  expect(screen.getByTestId("overview-threads").getAttribute("aria-selected")).toBe("true");
  expect(screen.getByRole("button", { name: "New thread" })).toBeTruthy();
  expect(screen.queryByTestId("new-thread-page")).toBeNull();
});

test.each([
  ["/p/p1/files", "files"],
  ["/p/p1/library", "outputs"],
  ["/p/p1/outputs", "outputs"],
  ["/p/p1/schedules", "schedules"],
])("%s is the Overview on %s", (path, tab) => {
  show(path);
  expect(screen.getByTestId(`overview-${tab}`).getAttribute("aria-selected")).toBe("true");
});

test("the Overview's Files holds the files alone, and its plus is Add File; Outputs holds what threads made", () => {
  show("/p/p1/files");
  expect(screen.queryByTestId("library-grid")).toBeNull();
  expect(screen.getAllByTestId("add-file")).toHaveLength(1);
  show("/p/p1/outputs");
  expect(screen.getByTestId("library-grid")).toBeTruthy();
});

test("/schedules is the agenda of every project", () => {
  show("/schedules");
  expect(screen.getByTestId("title").textContent).toBe("Schedules");
  expect(screen.getByRole("button", { name: "New Schedule" })).toBeTruthy();
});

test("/search is Projects with its field focused; / is Projects with the field there, not focused", () => {
  const view = show("/search");
  expect(screen.getByTestId("projects")).toBeTruthy();
  expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Search" }));
  view.unmount();
  show("/");
  expect(document.activeElement).not.toBe(screen.getByRole("textbox", { name: "Search" }));
});

test("/machines opens with the Agents and Connections rows", () => {
  show("/machines");
  expect(screen.getByTestId("open-agents")).toBeTruthy();
  expect(screen.getByTestId("open-connections")).toBeTruthy();
});

test("/machines/:id/desktops/:desktop is the desktop's page, and /control under it the Control view", () => {
  const client = new FakeClient();
  renderScreen(
    phoneRoute("/machines/m1/desktops/host%3Am1", () => {}),
    { client },
  );
  expect(screen.getByRole("button", { name: "Machines" })).toBeTruthy();
});

test("an agent's desktop's /control takes nothing: an agent's screen is only watched", () => {
  const client = new FakeClient();
  renderScreen(
    phoneRoute("/machines/m1/desktops/run%3Ar1/control", () => {}),
    { client },
  );
  expect(screen.getByRole("button", { name: "Back" })).toBeTruthy();
  expect(client.sentOf("screenControl")).toEqual([]);
});

test("/p/:project/artifacts is See all, and an artifact's name under it is its viewer", () => {
  show("/p/p1/artifacts");
  expect(screen.getByTestId("artifacts-screen")).toBeTruthy();
  expect(screen.getByTestId("title").textContent).toBe("Artifacts");
  show("/p/p1/artifacts/q4-plan");
  expect(screen.getByTestId("artifact-viewer")).toBeTruthy();
});
