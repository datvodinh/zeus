import { expect, test } from "vitest";
import { at } from "../../test/controlKit.ts";
import { machineVm, threadVm } from "../../test/vm.ts";
import { lineOf } from "./words.ts";

test.each([
  [{ status: "pending" }, "Wants to join"],
  [{ online: false }, "Offline"],
  [{ online: false, lastSeenMs: at(2020, 3, 4, 9, 5) }, "Offline since Mar 4 9:05"],
  [{ role: "capability", commands: [{ name: "q", signature: "q(sql)", write: false }] }, "1 command"],
  [{ role: "coordinator", hostedProjects: ["p1", "p2"] }, "Runs 2 projects"],
  [{ hostedProjects: ["p1"] }, "Runs 1 project"],
  [{ hostedProjects: ["p1"], activity: "work" as const }, "Working"],
  [{ activity: "work" as const }, "Working"],
  [{}, "Nothing running"],
])("a machine that is %j says %s", (over, want) => {
  expect(lineOf(machineVm(over), [])).toBe(want);
});

test("a machine at work names its first thread", () => {
  expect(lineOf(machineVm({ hostedProjects: ["p1"] }), [threadVm({ title: "Ship it" })])).toBe("Ship it");
});
