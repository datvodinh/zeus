import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { renderScreen } from "../test/render.tsx";
import { approvalVm, inboxView } from "../test/vm.ts";
import { PhoneTabs } from "./PhoneTabs.tsx";

const show = (path: string, client = new FakeClient()) => {
  renderScreen(<PhoneTabs path={path} />, { client });
  return client;
};

test("four tabs, as the iPhone's: Projects, Inbox, Schedules, Machines, and no Search button", () => {
  show("/");
  const bar = screen.getByTestId("tab-bar");
  expect(
    within(bar)
      .getAllByRole("button")
      .map((b) => b.getAttribute("aria-label")),
  ).toEqual(["Projects", "Inbox", "Schedules", "Machines"]);
  expect(screen.queryByRole("button", { name: "Search" })).toBeNull();
});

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

test("the Inbox tab carries its count, and none when nothing waits", async () => {
  const client = show("/");
  expect(screen.queryByTestId("inbox-badge")).toBeNull();
  client.inbox = inboxView({ pending: [approvalVm(), approvalVm({ id: "a2" })] });
  act(() => client.emit("inbox"));
  await waitFor(() => expect(screen.getByTestId("inbox-badge").textContent).toBe("2"));
});

test.each(["/p/p1", "/p/p1/threads", "/settings", "/machines/agents", "/t/t1"])(
  "a pushed page (%s) has no tab bar",
  (path) => {
    show(path);
    expect(screen.queryByTestId("tab-bar")).toBeNull();
  },
);
