import { RequestError } from "@app/client";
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

test("the Agents page has its own Back, and switching every agent off reads None", async () => {
  const { user } = show({ harnesses: ["claude-code"] });
  expect(screen.queryByTestId("agents-back")).toBeNull();
  await user.click(screen.getByTestId("approve-agents"));
  await user.click(screen.getByRole("switch", { name: "Claude Code" }));
  await user.click(screen.getByTestId("agents-back"));
  expect(screen.getByTestId("approve-agents").textContent).toBe("AgentsNone");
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

test("Approve steps up with the passkey when the broker asks, and sends once more", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn((path: string) =>
      Promise.resolve({
        ok: true,
        json: () => Promise.resolve(path === "/v1/auth/stepup/begin" ? { none: true } : {}),
        text: () => Promise.resolve(""),
      }),
    ),
  );
  const client = new FakeClient();
  let n = 0;
  client.on("machineDecide", () => {
    if (n++ === 0)
      throw new RequestError("forbidden", "Confirm with your passkey to approve a new computer", "passkey");
    return undefined;
  });
  const { user } = show({}, client);
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Mini is ready"));
  expect(client.sentOf("machineDecide")).toHaveLength(2);
  expect(vi.mocked(fetch).mock.calls.map((c) => c[0])).toContain("/v1/auth/stepup/begin");
  expect(screen.queryByTestId("pair-error")).toBeNull();
});

test("Reject never asks for the passkey", async () => {
  const client = new FakeClient().fail("machineDecide", "forbidden", "Confirm with your passkey", "passkey");
  const { user } = show({}, client);
  await user.click(screen.getByTestId("reject"));
  expect((await screen.findByTestId("pair-error")).textContent).toBe("Confirm with your passkey");
  expect(client.sentOf("machineDecide")).toHaveLength(1);
});
