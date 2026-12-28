import type { DesktopVm } from "@app/client";
import { expect, test } from "vitest";
import { desktopVm, machineVm } from "../../test/vm.ts";
import { desktopPath, doingOn, findDesktop, locked, sortDesktops } from "./desktop.ts";

test.each([
  [{ state: "off" as const, driver: "you" as const }, "Off"],
  [{ state: "booting" as const }, "Starting"],
  [{ driver: "you" as const, threadTitle: "Fix login" }, "You have control"],
  [{ driver: "agent" as const, threadTitle: "Fix login" }, "Fix login"],
  [{ driver: "agent" as const }, "An agent is using it"],
  [{ driver: "agent" as const, driverHarness: "codex" }, "Codex is using it"],
  [{}, "Nothing running"],
])("a screen with %j says %j", (over, want) => {
  expect(doingOn(desktopVm(over))).toBe(want);
});

test("a screen is found by its id, or by the run it belongs to while the fleet names it otherwise", () => {
  const ds = [desktopVm({ id: "run:r1" }), desktopVm({ id: "box:7", run: "r2" }), desktopVm({ id: "d3" })];
  expect(findDesktop(ds, "run:r1")).toBe(ds[0]);
  expect(findDesktop(ds, "run:r2")).toBe(ds[1]);
  expect(findDesktop(ds, "run:")).toBeUndefined();
});

test("the ones an agent drives come first, then yours, then free ones by name, and those not ready last", () => {
  const ds: DesktopVm[] = [
    desktopVm({ id: "off", state: "off", driver: "agent" }),
    desktopVm({ id: "b", title: "B" }),
    desktopVm({ id: "a", title: "A" }),
    desktopVm({ id: "you", driver: "you" }),
    desktopVm({ id: "agent", driver: "agent" }),
  ];
  expect(sortDesktops(ds).map((d) => d.id)).toEqual(["agent", "you", "a", "b", "off"]);
});

test("a machine's own screen is locked until it is switched on there", () => {
  const host = desktopVm({ id: "host:m1", kind: "host" });
  expect(locked(host, [machineVm({ id: "m1", hostOn: false })])).toBe(true);
  expect(locked(host, [])).toBe(true);
  expect(locked(host, [machineVm({ id: "m1", hostOn: true })])).toBe(false);
  expect(locked(desktopVm(), [])).toBe(false);
});

test("a screen's address keeps what stands in its id", () => {
  expect(desktopPath({ machine: "m 1", id: "run:a/b" })).toBe("/machines/m%201/desktops/run%3Aa%2Fb");
});
