import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { renderScreen } from "../test/render.tsx";
import { chatView, threadVm } from "../test/vm.ts";
import { Overview, type OverviewTab } from "./Overview.tsx";

function show(tab: OverviewTab, wide = false) {
  const client = new FakeClient()
    .on("filesList", () => ({ case: "files", value: { files: [] } }))
    .on("scheduleList", () => ({ case: "schedules", value: { schedules: [] } }))
    .on("machineList", () => ({ case: "machines", value: { machines: [] } }));
  client.chats.set("p1", chatView({ threads: [threadVm({ id: "t9", title: "Open me" })] }));
  renderScreen(<Overview project="p1" tab={tab} />, { client, wide, place: wide ? "pane" : "main" });
  return client;
}

const tabs = () => within(screen.getByRole("tablist"));

test("on a phone it is a pushed page: Back to the chat, the title Overview, the plus and the tabs under them", async () => {
  const user = userEvent.setup();
  show("threads");
  expect(screen.getByTestId("title").textContent).toBe("Overview");
  expect(tabs().getByRole("tab", { name: "Threads" }).getAttribute("aria-selected")).toBe("true");
  expect(screen.getAllByTestId("thread-card")).toHaveLength(1);
  expect(screen.queryByTestId("open-threads")).toBeNull();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/p/p1");
});

test("on a phone the plus on Threads opens the empty New thread page", async () => {
  const user = userEvent.setup();
  show("threads");
  await user.click(screen.getByRole("button", { name: "New thread" }));
  expect(location.pathname).toBe("/p/p1/threads/new");
});

test("on a phone Files holds the project's files alone, with Add File as the plus", async () => {
  show("files");
  expect(await screen.findByTestId("files-list")).toBeTruthy();
  expect(screen.queryByTestId("library-grid")).toBeNull();
  expect(screen.getAllByTestId("add-file")).toHaveLength(1);
  expect(screen.queryByRole("button", { name: "New thread" })).toBeNull();
});

test("Outputs holds what the threads made, with no plus", async () => {
  show("outputs");
  expect(await screen.findByTestId("library-grid")).toBeTruthy();
  expect(screen.queryByTestId("add-file")).toBeNull();
  expect(screen.queryByRole("button", { name: "New thread" })).toBeNull();
});

test("on a phone the plus on Schedules opens New Schedule", async () => {
  const user = userEvent.setup();
  show("schedules");
  await screen.findByTestId("schedules-empty");
  await user.click(screen.getByRole("button", { name: "New Schedule" }));
  expect(await screen.findByTestId("new-schedule-sheet")).toBeTruthy();
});

test("the tabs switch in place", async () => {
  const user = userEvent.setup();
  show("threads");
  await user.click(tabs().getByRole("tab", { name: "Files" }));
  expect(location.pathname).toBe("/p/p1/files");
  await user.click(tabs().getByRole("tab", { name: "Schedules" }));
  expect(location.pathname).toBe("/p/p1/schedules");
});

test("wide, it keeps the pane's toolbar line with the threads button and no Back or title", () => {
  show("threads", true);
  expect(screen.getByTestId("open-threads")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  expect(screen.queryByTestId("title")).toBeNull();
});
