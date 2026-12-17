import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { desktopVm, fleetView, machineVm } from "../../test/vm.ts";
import { DesktopGrid } from "./DesktopGrid.tsx";
import { driverOf } from "./words.ts";

afterEach(() => history.replaceState(null, "", "/"));

const host = desktopVm({ id: "host:m1", kind: "host", standing: true, state: "ready", title: "Real screen" });
const agent = desktopVm({
  id: "run:r1",
  run: "r1",
  thread: "t1",
  threadTitle: "Fix login",
  title: "Fix login",
  driver: "agent",
  driverHarness: "claude-code",
});

function show(m = machineVm({ id: "m1", desktops: true, host: true }), desktops = [host, agent]) {
  const client = new FakeClient();
  client.fleet = fleetView({
    machines: [m, machineVm({ id: "m2" })],
    desktops: [...desktops, desktopVm({ id: "x", machine: "m2" })],
  });
  renderScreen(<DesktopGrid m={m} />, { client });
  return client;
}

test("a tile opens its desktop's page", async () => {
  show();
  await userEvent.click(screen.getByTestId("desktop-t1"));
  expect(location.pathname).toBe("/machines/m1/desktops/run%3Ar1");
});

test.each([
  [{ state: "booting" as const }, "Booting"],
  [{ driver: "you" as const }, "You’re in control"],
  [{ driver: "agent" as const }, "The agent driving"],
  [{ driver: "agent" as const, driverHarness: "codex" }, "Codex driving"],
])("%j says %j", (over, want) => {
  expect(driverOf(desktopVm(over))).toBe(want);
});
