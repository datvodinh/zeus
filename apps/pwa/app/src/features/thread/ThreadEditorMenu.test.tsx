import type { RunVm } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { ThreadScreen } from "./ThreadScreen.tsx";

const run = { id: "r1", machine: "m1", machineName: "linux-02", state: "running" } as RunVm;
const box = { id: "m1", name: "linux-02", editor: true, online: true, status: "approved" };

function show(machine: object = box, runs = [run]) {
  const c = new FakeClient().on("machineList", () => ({ case: "machines", value: { machines: [machine] } }));
  c.threads.set("t1", threadView({ runs, thread: threadVm() }));
  return renderScreen(<ThreadScreen id="t1" />, { client: c, wide: true });
}

const offered = async () => {
  await userEvent.click(screen.getByTestId("thread-more"));
  return screen.getAllByRole("menuitem").map((m) => m.textContent);
};

test("VS Code opens in the folder of the thread, on the machine it runs on", async () => {
  const c = show();
  await waitFor(() => expect(c.sentOf("machineList")).toHaveLength(1));
  await waitFor(async () => expect(await offered()).toContain("Open VS Code"));
  await userEvent.click(screen.getByTestId("thread-editor"));
  expect(location.pathname).toBe("/t/t1/editor");
});

test.each([
  ["with no editor", { ...box, editor: false }],
  ["that is off", { ...box, online: false }],
  ["not approved yet", { ...box, status: "pending" }],
])("it is not offered on a machine %s", async (_, m) => {
  const c = show(m);
  await waitFor(() => expect(c.sentOf("machineList")).toHaveLength(1));
  expect(await offered()).not.toContain("Open VS Code");
});

test("a thread that never ran asks for no machine", async () => {
  const c = show(box, []);
  expect(await offered()).not.toContain("Open VS Code");
  expect(c.sentOf("machineList")).toEqual([]);
});
