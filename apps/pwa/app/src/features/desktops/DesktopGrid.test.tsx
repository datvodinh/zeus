import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, desktopVm, fleetView, machineVm, threadView, threadVm } from "../../test/vm.ts";
import { DesktopGrid } from "./DesktopGrid.tsx";

const m = machineVm({ id: "m1", desktops: true, host: true });

function show(client = new FakeClient()) {
  client.fleet = fleetView({
    machines: [m, machineVm({ id: "m2" })],
    desktops: [
      desktopVm({ id: "host:m1", kind: "host", standing: true, title: "Real screen" }),
      desktopVm({ id: "run:r1", run: "r1", thread: "t1", threadTitle: "Fix login", driver: "agent" }),
      desktopVm({ id: "d9", title: "Test bench" }),
      desktopVm({ id: "x", machine: "m2" }),
    ],
  });
  renderScreen(<DesktopGrid m={m} />, { client });
}

const tiles = () => screen.queryAllByTestId("desktop-tile-status").map((t) => t.textContent);

test("a machine shows its own screens only, and a tile opens its page", async () => {
  show();
  expect(tiles()).toEqual(["Fix login", "Free"]);
  expect(screen.getByTestId("real-screen")).toBeTruthy();
  await userEvent.click(screen.getByTestId("desktop-t1"));
  expect(location.pathname).toBe("/machines/m1/desktops/run%3Ar1");
});

test("a thread the machine's page already lists is not shown a second time", () => {
  const client = new FakeClient();
  client.chats.set("p1", chatView({ project: "p1", threads: [threadVm({ active: true })] }));
  client.threads.set("t1", threadView({ runs: [{ id: "r1", machine: "m1" }] as never }));
  show(client);
  expect(tiles()).toEqual(["Free"]);
});
