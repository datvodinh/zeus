import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { renderScreen } from "../test/render.tsx";
import { PhoneTabs } from "./PhoneTabs.tsx";

const show = (path: string, client = new FakeClient()) => {
  renderScreen(<PhoneTabs path={path} />, { client });
  return client;
};

test.each([
  ["/", "Projects"],
  ["/search", "Projects"],
  ["/inbox", "Inbox"],
  ["/schedules", "Schedules"],
  ["/machines", "Machines"],
])("on %s the %s tab is on", (path, on) => {
  show(path);
  for (const b of within(screen.getByTestId("tab-bar")).getAllByRole("button"))
    expect(b.className.includes("on")).toBe(b.getAttribute("aria-label") === on);
});

test.each([
  ["Inbox", "/inbox"],
  ["Schedules", "/schedules"],
  ["Machines", "/machines"],
  ["Projects", "/"],
])("the %s tab goes to %s", async (tab, path) => {
  show(tab === "Projects" ? "/inbox" : "/");
  await userEvent.click(screen.getByRole("button", { name: tab }));
  expect(location.pathname).toBe(path);
});

test.each(["/p/p1", "/p/p1/threads", "/settings", "/machines/agents", "/t/t1"])(
  "a pushed page (%s) has no tab bar",
  (path) => {
    show(path);
    expect(screen.queryByTestId("tab-bar")).toBeNull();
  },
);
