import { act, renderHook } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { useToast } from "../lib/toast.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { useApprove, type WaitingMachine } from "./useApprove.ts";

const waiting = (over: Partial<WaitingMachine> = {}): WaitingMachine => ({
  id: "m1",
  name: "Studio",
  os: "darwin",
  arch: "arm64",
  harnesses: ["claude-code", "codex", "script", "opencode"],
  env: "",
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

test("offers the computer's agents without scripts, with all but Codex switched on, in Development", () => {
  const { result } = setup(waiting());
  expect(result.current.a.offered).toEqual(["claude-code", "codex", "opencode"]);
  expect(result.current.a.on).toEqual(["claude-code", "opencode"]);
  expect(result.current.a.env).toBe("dev");
  expect(result.current.a.threads).toBe(true);
});

test("a computer that names no agents is offered the standard three", () => {
  const { result } = setup(waiting({ harnesses: [] }));
  expect(result.current.a.offered).toEqual(["claude-code", "codex", "computer-use"]);
});

test("the environment the computer asked for is the starting choice", () => {
  const { result } = setup(waiting({ env: "staging" }));
  expect(result.current.a.env).toBe("staging");
});

test("approve sends the environment and the agents switched on, in the offered order, then toasts and tells the caller", async () => {
  const { result, client, onApproved } = setup(waiting());
  act(() => {
    result.current.a.setEnv("prod");
    result.current.a.toggle("codex", true);
    result.current.a.toggle("claude-code", false);
  });
  await act(() => result.current.a.decide("approve"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "approve", env: "prod", harnesses: ["codex", "opencode"], role: "" },
  ]);
  expect(result.current.toast?.text).toBe("Studio is ready");
  expect(onApproved).toHaveBeenCalledWith("Studio");
});

test("with threads off the computer is approved as a coordinator host", async () => {
  const { result, client } = setup(waiting());
  act(() => result.current.a.setThreads(false));
  await act(() => result.current.a.decide("approve"));
  expect(client.sentOf("machineDecide")[0].role).toBe("coordinator");
});

test("revoke sends no environment, agents or role and tells nobody it is ready", async () => {
  const { result, client, onApproved } = setup(waiting());
  act(() => result.current.a.setThreads(false));
  await act(() => result.current.a.decide("revoke"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "revoke", env: "", harnesses: [], role: "" },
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

test("with no computer waiting, deciding sends nothing", async () => {
  const { result, client } = setup(undefined);
  expect(result.current.a.offered).toEqual([]);
  await act(() => result.current.a.decide("approve"));
  expect(client.sent).toEqual([]);
});

test("another computer asking starts the choices over", () => {
  const { result, rerender } = setup(waiting());
  act(() => {
    result.current.a.setEnv("prod");
    result.current.a.setAgents(true);
    result.current.a.setThreads(false);
    result.current.a.toggle("claude-code", false);
  });
  rerender({ m: waiting({ id: "m2", harnesses: ["codex", "opencode"] }) });
  expect(result.current.a.env).toBe("dev");
  expect(result.current.a.agents).toBe(false);
  expect(result.current.a.threads).toBe(true);
  expect(result.current.a.on).toEqual(["opencode"]);
});

test("the same computer re-rendered keeps the choices made", () => {
  const { result, rerender } = setup(waiting());
  act(() => result.current.a.setEnv("prod"));
  rerender({ m: waiting({ name: "Renamed" }) });
  expect(result.current.a.env).toBe("prod");
});
