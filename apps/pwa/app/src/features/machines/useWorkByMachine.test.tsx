import { renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, wrapper } from "../../test/render.tsx";
import { chatView, machineVm, threadView, threadVm } from "../../test/vm.ts";
import { activityOf, useWorkByMachine } from "./useWorkByMachine.ts";

test.each([
  [{ online: false, activity: "work" as const }, "off"],
  [{ online: true, activity: "work" as const }, "work"],
  [{ online: true, activity: "idle" as const }, "idle"],
  [{ online: true, activity: "off" as const }, "idle"],
])("activityOf(%j) is %s: an offline computer is off whatever it last reported", (over, want) => {
  expect(activityOf(machineVm(over))).toBe(want);
});

test("a computer with a working thread on it is working, whatever it last reported", () => {
  expect(activityOf(machineVm({ online: true, activity: "idle" }), 1)).toBe("work");
  expect(activityOf(machineVm({ online: false, activity: "idle" }), 1)).toBe("off");
});

const run = (id: string, machine: string) => ({
  id,
  machine,
  machineName: machine,
  state: "running",
  harness: "claude-code",
  model: "",
  startedMs: 0,
  endedMs: 0,
});

test("groups the working threads of every project by the machine of their latest run", () => {
  const client = new FakeClient();
  client.chats.set(
    "p1",
    chatView({
      threads: [
        threadVm({ id: "t1" }),
        threadVm({ id: "t2", state: "done" }),
        threadVm({ id: "t3" }),
        threadVm({ id: "t4" }),
      ],
    }),
  );
  client.chats.set("p2", chatView({ project: "p2", threads: [threadVm({ id: "t5", project: "p2" })] }));
  client.threads.set("t1", threadView({ runs: [run("r0", "m9"), run("r1", "m1")] }));
  client.threads.set("t2", threadView({ runs: [run("r2", "m1")] }));
  client.threads.set("t3", threadView({ runs: [] }));
  client.threads.set("t4", threadView({ runs: [run("r4", "m2")] }));
  client.threads.set("t5", threadView({ runs: [run("r5", "m1")] }));
  const { Wrap } = wrapper({ client, projects: [project({ id: "p1" }), project({ id: "p2" })] });
  const { result } = renderHook(() => useWorkByMachine(), { wrapper: Wrap });
  const ids = Object.fromEntries([...result.current].map(([m, ts]) => [m, ts.map((t) => t.id)]));
  expect(ids).toEqual({ m1: ["t1", "t5"], m2: ["t4"] });
  expect([...client.watched.keys()].toSorted()).toEqual([
    "chat:p1",
    "chat:p2",
    "thread:t1",
    "thread:t3",
    "thread:t4",
    "thread:t5",
  ]);
});

test("with nothing working the map is empty", () => {
  const { Wrap } = wrapper();
  const { result } = renderHook(() => useWorkByMachine(), { wrapper: Wrap });
  expect(result.current.size).toBe(0);
});
