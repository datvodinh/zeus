import { act, renderHook } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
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
  const onApproved = vi.fn();
  const { Wrap } = wrapper({ client });
  const hook = renderHook(({ m }) => ({ a: useApprove(m, onApproved), toast: useToast() }), {
    wrapper: Wrap,
    initialProps: { m: machine },
  });
  return { ...hook, client, onApproved };
}

test("revoke sends no agents or role and tells nobody it is ready", async () => {
  const { result, client, onApproved } = setup(waiting());
  act(() => result.current.a.setThreads(false));
  await act(() => result.current.a.decide("revoke"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "revoke", harnesses: [], role: "" },
  ]);
  expect(onApproved).not.toHaveBeenCalled();
  expect(result.current.toast).toBeNull();
});

test("a refusal shows the broker's message, and the next try clears it", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Only the owner can approve");
  const { result, onApproved } = setup(waiting(), client);
  await act(() => result.current.a.decide("approve"));
  expect(result.current.a.err).toBe("Only the owner can approve");
  expect(onApproved).not.toHaveBeenCalled();
  client.on("machineDecide", () => undefined);
  await act(() => result.current.a.decide("approve"));
  expect(result.current.a.err).toBe("");
});

test("another computer asking starts the choices over", () => {
  const { result, rerender } = setup(waiting());
  act(() => {
    result.current.a.setAgents(true);
    result.current.a.setThreads(false);
    result.current.a.toggle("claude-code", false);
  });
  rerender({ m: waiting({ id: "m2", harnesses: ["codex", "opencode"] }) });
  expect(result.current.a.agents).toBe(false);
  expect(result.current.a.threads).toBe(true);
  expect(result.current.a.on).toEqual(["opencode"]);
});
