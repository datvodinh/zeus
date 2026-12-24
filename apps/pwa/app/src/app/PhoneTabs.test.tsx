import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { renderScreen } from "../test/render.tsx";
import { PhoneTabs } from "./PhoneTabs.tsx";

const show = (path: string) => renderScreen(<PhoneTabs path={path} />);

test.each([
  ["/", "Projects"],
  ["/inbox", "Inbox"],
  ["/inbox/ap_1", "Inbox"],
  ["/schedules", "Agenda"],
  ["/machines", "Machines"],
  ["/machines/agents", "Machines"],
])("on %s the %s tab is the one you are on", (path, on) => {
  show(path);
  const tabs = within(screen.getByRole("navigation", { name: "Pages" })).getAllByRole("button");
  expect(tabs.filter((b) => b.getAttribute("aria-current")).map((b) => b.getAttribute("aria-label"))).toEqual(
    [on],
  );
});

test.each([
  ["Projects", "/"],
  ["Inbox", "/inbox"],
  ["Agenda", "/schedules"],
  ["Machines", "/machines"],
  ["Search", "/search"],
])("%s goes to %s", async (name, path) => {
  history.replaceState(null, "", "/elsewhere");
  show("/");
  await userEvent.click(screen.getByRole("button", { name }));
  expect(location.pathname).toBe(path);
});

test.each(["/p/p1", "/p/p1/threads", "/settings", "/search", "/machines/connections", "/t/t1"])(
  "a page opened from a tab (%s) has no tab bar",
  (path) => {
    show(path);
    expect(screen.queryByTestId("tab-bar")).toBeNull();
  },
);
