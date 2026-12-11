import { act, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { desktopVm, fleetView, machineVm } from "../../test/vm.ts";
import { DesktopGrid } from "./DesktopGrid.tsx";
import { driverOf, findDesktop, sortDesktops } from "./words.ts";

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

const tiles = () => within(screen.getByTestId("desktops")).getAllByRole("button");

test("a tile per desktop of this computer, the real screen first, each with its driver", () => {
  show();
  expect(tiles().map((t) => t.getAttribute("data-testid"))).toEqual(["desktop-host", "desktop-t1"]);
  expect(tiles().map((t) => within(t).getByTestId("desktop-status").textContent)).toEqual([
    "Nobody · ready",
    "Claude Code driving",
  ]);
});

test("thumbnails feed the tiles: one watch per ready desktop, none for the locked real screen", () => {
  const client = show();
  expect(client.desktops()).toEqual(["run:r1 thumb"]);
  act(() =>
    client.pushDesktop("run:r1", {
      run: "r1",
      url: "data:t",
      width: 320,
      height: 200,
      frame: 1,
      thumb: true,
    }),
  );
  expect(screen.getByTestId("desktop-t1").querySelector("img")?.getAttribute("src")).toBe("data:t");
});

test("with the real screen turned on, its tile is watched too", () => {
  const client = show(machineVm({ id: "m1", desktops: true, host: true, hostOn: true }));
  expect(client.desktops().toSorted()).toEqual(["host:m1 thumb", "run:r1 thumb"]);
});

test("a tile opens its desktop's page", async () => {
  show();
  await userEvent.click(screen.getByTestId("desktop-t1"));
  expect(location.pathname).toBe("/machines/m1/desktops/run%3Ar1");
});

test("the Real screen group shows only where the computer can show its screen", () => {
  show(machineVm({ id: "m1", desktops: true }), [agent]);
  expect(screen.queryByTestId("real-screen")).toBeNull();
  expect(tiles()).toHaveLength(1);
});

test("a computer with no desktops and no real screen has no Screen group", () => {
  show(machineVm({ id: "m1" }), []);
  expect(screen.queryByTestId("desktops")).toBeNull();
  expect(screen.queryByTestId("real-screen")).toBeNull();
});

test.each([
  [{ state: "booting" as const }, "Booting"],
  [{ driver: "you" as const }, "You’re in control"],
  [{ driver: "agent" as const }, "The agent driving"],
  [{ driver: "agent" as const, driverHarness: "codex" }, "Codex driving"],
])("%j says %j", (over, want) => {
  expect(driverOf(desktopVm(over))).toBe(want);
});

test("a run's key finds the real screen lent to that run", () => {
  const lent = desktopVm({ id: "host:m1", kind: "host", run: "r9" });
  expect(findDesktop([agent, lent], "run:r9")).toBe(lent);
  expect(findDesktop([agent, lent], "run:r1")).toBe(agent);
  expect(findDesktop([agent], "run:r9")).toBeUndefined();
});

test("the real screen comes first, even before an agent driving its own", () => {
  const off = desktopVm({ id: "host:m1", kind: "host", standing: true, state: "off", title: "Z" });
  expect(sortDesktops([agent, off]).map((d) => d.id)).toEqual(["host:m1", "run:r1"]);
});
