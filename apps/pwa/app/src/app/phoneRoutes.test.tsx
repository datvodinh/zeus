import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { phoneRoute } from "./phoneRoutes.tsx";

const show = (path: string) =>
  render(
    phoneRoute(path, () => {}),
    { wrapper: wrapper({ client: new FakeClient() }).Wrap },
  );

test.each([
  ["/p/p1/files", "files"],
  ["/p/p1/artifacts", "files"],
  ["/p/p1/artifacts/files", "files"],
  ["/p/p1/artifacts/assets", "outputs"],
  ["/p/p1/library", "outputs"],
  ["/p/p1/outputs", "outputs"],
  ["/p/p1/schedules", "schedules"],
])("%s is the Overview on %s", (path, tab) => {
  show(path);
  expect(screen.getByTestId(`overview-${tab}`).getAttribute("aria-selected")).toBe("true");
});

test("/search is Projects with its field focused; / is Projects with the field there, not focused", () => {
  const view = show("/search");
  expect(screen.getByTestId("projects")).toBeTruthy();
  expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Search" }));
  view.unmount();
  show("/");
  expect(document.activeElement).not.toBe(screen.getByRole("textbox", { name: "Search" }));
});
