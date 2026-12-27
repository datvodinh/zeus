import { expect, test } from "vitest";
import { at, machine } from "../../test/controlKit.ts";
import { machineVm, threadVm } from "../../test/vm.ts";
import { lineOf, loads, size, systemOf } from "./words.ts";

const GB = 2n ** 30n;

test.each([
  [{ status: "pending" }, "Wants to join"],
  [{ online: false }, "Offline"],
  [{ online: false, lastSeenMs: at(2020, 3, 4, 9, 5) }, "Offline since Mar 4 9:05"],
  [{ role: "capability", commands: [{ name: "q", signature: "q(sql)", write: false }] }, "1 command"],
  [{ role: "coordinator", hostedProjects: ["p1", "p2"] }, "Runs 2 projects"],
  [{ hostedProjects: ["p1"] }, "Runs 1 project"],
  [{ hostedProjects: ["p1"], activity: "work" as const }, "Working"],
  [{ activity: "work" as const }, "Working"],
  [{}, "Free"],
])("a machine that is %j says %s", (over, want) => {
  expect(lineOf(machineVm(over), [])).toBe(want);
});

test("a machine at work names its first thread", () => {
  expect(lineOf(machineVm({ hostedProjects: ["p1"] }), [threadVm({ title: "Ship it" })])).toBe("Ship it");
});

test.each([
  [GB / 2n, "0.5 GB"],
  [GB * 8n, "8 GB"],
  [(GB * 157n) / 10n, "16 GB"],
  [GB * 1024n, "1 TB"],
  [GB * 1536n, "1.5 TB"],
])("%i bytes read %s", (bytes, want) => {
  expect(size(bytes)).toBe(want);
});

const hardware = { cpu: "Apple M4", memoryBytes: GB * 32n, diskBytes: GB * 1024n };

test("its hardware shows what is in use while it is online, and only what it has while it is off", () => {
  const load = { cpu: 0.42, memory: 0.5, diskFreeBytes: GB * 200n };
  expect(loads(machine({ hardware, load }))).toEqual([
    ["Processor", "42%"],
    ["Memory", "16 of 32 GB"],
    ["Disk", "200 GB free"],
  ]);
  expect(loads(machine({ hardware, load, online: false }))).toEqual([
    ["Memory", "32 GB"],
    ["Disk", "1 TB"],
  ]);
  expect(loads(machine())).toEqual([]);
});

test("a machine is named by its system and its processor, else its kind", () => {
  expect(systemOf(machineVm(), machine({ hardware }))).toBe("macOS, Apple M4");
  expect(systemOf(machineVm({ os: "linux", arch: "amd64" }))).toBe("Linux, amd64");
});
