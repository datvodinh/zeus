import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { machineVm } from "../../test/vm.ts";
import { WaitingMachine } from "./WaitingMachine.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

function show(over: Parameters<typeof machineVm>[0] = {}, client = new FakeClient()) {
  renderScreen(
    <WaitingMachine machine={machineVm({ id: "w1", name: "Mini", status: "pending", ...over })} />,
    {
      client,
    },
  );
  return { client, user: userEvent.setup() };
}

test("offers the agents the computer reported, all on except Codex, and never the script runner", async () => {
  const { user } = show({ harnesses: ["claude-code", "codex", "opencode", "script"] });
  expect(screen.getByTestId("approve-agents").textContent).toBe("Agents2 of 3");
  await user.click(screen.getByTestId("approve-agents"));
  const switches = screen.getAllByRole("switch");
  expect(switches.map((s) => [s.getAttribute("aria-label"), s.getAttribute("aria-checked")])).toEqual([
    ["Claude Code", "true"],
    ["Codex", "false"],
    ["OpenCode", "true"],
  ]);
});

test("a computer that reported no agents is offered the default three", async () => {
  const { user } = show({ harnesses: [] });
  await user.click(screen.getByTestId("approve-agents"));
  expect(screen.getAllByRole("switch").map((s) => s.getAttribute("aria-label"))).toEqual([
    "Claude Code",
    "Codex",
    "Computer Use",
  ]);
});

test("the Agents page has its own Back, and switching every agent off reads None", async () => {
  const { user } = show({ harnesses: ["claude-code"] });
  expect(screen.queryByTestId("agents-back")).toBeNull();
  await user.click(screen.getByTestId("approve-agents"));
  await user.click(screen.getByRole("switch", { name: "Claude Code" }));
  await user.click(screen.getByTestId("agents-back"));
  expect(screen.getByTestId("approve-agents").textContent).toBe("AgentsNone");
});

test("the environment starts at the one the computer asked for, Dev when it asked for none", () => {
  show({ env: "" });
  expect(screen.getByRole("tab", { name: "Dev" }).getAttribute("aria-selected")).toBe("true");
});

test("Approve and Add sends what was chosen, in the order the agents were offered", async () => {
  const { client, user } = show({ env: "prod", harnesses: ["claude-code", "codex"] });
  await user.click(screen.getByRole("tab", { name: "Staging" }));
  await user.click(screen.getByTestId("approve-agents"));
  await user.click(screen.getByRole("switch", { name: "Claude Code" }));
  await user.click(screen.getByRole("switch", { name: "Codex" }));
  await user.click(screen.getByRole("switch", { name: "Claude Code" }));
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Mini is ready"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "w1", decision: "approve", env: "staging", harnesses: ["claude-code", "codex"], role: "" },
  ]);
});

test("Reject sends a revoke and says nothing", async () => {
  const { client, user } = show({ env: "prod" });
  await user.click(screen.getByTestId("reject"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "w1", decision: "revoke", env: "", harnesses: [], role: "" },
  ]);
  expect(toast).not.toHaveBeenCalled();
});

test("a refusal is shown above the buttons, and cleared by the next try", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Step up first");
  const { user } = show({}, client);
  expect(screen.queryByTestId("pair-error")).toBeNull();
  await user.click(screen.getByTestId("approve-add"));
  expect((await screen.findByTestId("pair-error")).textContent).toBe("Step up first");
  client.on("machineDecide", () => undefined);
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(screen.queryByTestId("pair-error")).toBeNull());
});
