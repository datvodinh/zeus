import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { useApprove, type WaitingMachine } from "./useApprove.ts";

const waiting = (over: Partial<WaitingMachine> = {}): WaitingMachine => ({
  id: "m1",
  name: "Studio",
  os: "darwin",
  arch: "arm64",
  harnesses: ["claude-code", "codex", "script", "opencode"],
  ...over,
});

function setup(machine: WaitingMachine | undefined, client = new FakeClient()) {
  const { Wrap } = wrapper({ client });
  const hook = renderHook(({ m }) => useApprove(m), { wrapper: Wrap, initialProps: { m: machine } });
  return { ...hook, client };
}

test("revoke sends no agents or role", async () => {
  const { result, client } = setup(waiting());
  act(() => result.current.setThreads(false));
  await act(() => result.current.decide("revoke"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "revoke", harnesses: [], role: "" },
  ]);
});

test("a refusal shows the broker's message, and the next try clears it", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Only the owner can approve");
  const { result } = setup(waiting(), client);
  await act(() => result.current.decide("approve"));
  expect(result.current.err).toBe("Only the owner can approve");
  client.on("machineDecide", () => undefined);
  await act(() => result.current.decide("approve"));
  expect(result.current.err).toBe("");
});

test("another computer asking starts the choices over", () => {
  const { result, rerender } = setup(waiting());
  act(() => {
    result.current.setAgents(true);
    result.current.setThreads(false);
    result.current.toggle("claude-code", false);
  });
  rerender({ m: waiting({ id: "m2", harnesses: ["codex", "opencode"] }) });
  expect(result.current.agents).toBe(false);
  expect(result.current.threads).toBe(true);
  expect(result.current.on).toEqual(["codex", "opencode"]);
});

test("agents the machine names a moment later start on, and one you turned off stays off", () => {
  const { result, rerender } = setup(waiting({ harnesses: [] }));
  act(() => result.current.toggle("codex", false));
  rerender({ m: waiting() });
  expect(result.current.on).toEqual(["claude-code", "opencode"]);
});

test.each([
  ["all of them, also those it gets later", [], []],
  ["those you left on", ["codex"], ["claude-code", "opencode"]],
  ["none but its own scripts", ["claude-code", "codex", "opencode"], ["script"]],
])("approving allows %s", async (_, off, sent) => {
  const { result, client } = setup(waiting());
  for (const h of off) act(() => result.current.toggle(h, false));
  await act(() => result.current.decide("approve"));
  expect(client.sentOf("machineDecide")[0]?.harnesses).toEqual(sent);
});
