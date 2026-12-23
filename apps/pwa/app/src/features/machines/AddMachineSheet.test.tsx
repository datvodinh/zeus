import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { AddMachineSheet } from "./AddMachineSheet.tsx";

const old = machineVm({ id: "old" });
const asking = machineVm({
  id: "new",
  name: "Mini",
  status: "pending",
  os: "linux",
  arch: "amd64",
  harnesses: ["claude-code", "codex", "script"],
});

function open({ named = true } = {}) {
  const client = new FakeClient().on("setupCodeCreate", () => {
    const n = client.sentOf("setupCodeCreate").length;
    return {
      case: "setupCode",
      value: {
        id: named ? `sc${n}` : "",
        code: `tiger${n}#9`,
        command: `curl https://x/install | sh -s tiger${n}#9`,
        expiresMs: BigInt(Date.now() + 600_000),
      },
    };
  });
  client.fleet = fleetView({ machines: [old] });
  const onClose = vi.fn();
  renderScreen(<AddMachineSheet onClose={onClose} />, { client });
  const show = (over: Parameters<typeof fleetView>[0]) =>
    act(() => {
      client.fleet = fleetView(over);
      client.emit("fleet");
    });
  const report = (state: string, failure = "", machines = client.fleet.machines) =>
    show({
      machines,
      setupCodes: [
        {
          id: "sc1",
          state,
          failure,
          expiresMs: Date.now() + 600_000,
          machine: "new",
          machineName: "Mini",
          os: "linux",
          arch: "amd64",
        },
      ],
    });
  return { client, onClose, show, report, user: userEvent.setup() };
}

test("a machine is added with the agents you leave on, and with what it does for you", async () => {
  const { client, onClose, show, user } = open({ named: false });
  await screen.findByTestId("command");
  show({ machines: [old, asking] });
  await user.type(await screen.findByTestId("add-machine-description"), "  Builds the site ");
  await user.click(screen.getByTestId("approve-agents"));
  expect(screen.getByRole("dialog", { name: "Agents" })).toBeTruthy();
  await user.click(screen.getByRole("switch", { name: "Codex" }));
  await user.click(screen.getByTestId("sheet-back"));
  expect(screen.getByTestId("approve-agents").textContent).toBe("AgentsAll");
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(onClose).toHaveBeenCalledOnce());
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "new", decision: "approve", harnesses: ["claude-code", "codex"], role: "" },
    { machine: "new", decision: "update", description: "Builds the site" },
  ]);
});

test("with Runs threads off it joins only to run projects", async () => {
  const { client, show, user } = open({ named: false });
  await screen.findByTestId("command");
  show({ machines: [old, asking] });
  await user.click(await screen.findByRole("switch", { name: "Runs threads" }));
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(client.sentOf("machineDecide")).toHaveLength(1));
  expect(client.sentOf("machineDecide")[0]).toMatchObject({ decision: "approve", role: "coordinator" });
});

test("the sheet follows the machine from its key to ready, and only Done closes it", async () => {
  const { client, onClose, report, user } = open();
  expect((await screen.findByTestId("command")).textContent).toContain("tiger1");
  await waitFor(() => expect(screen.getByTestId("pair-time").textContent).toContain("for 10 minutes."));
  report("joining");
  expect((await screen.findByTestId("pair-joining")).textContent).toBe("Mini is proving its keyLinux, amd64");
  report("awaiting_approval", "", [old, { ...asking, fingerprint: "K7QF 2MXD 9RTA" }]);
  expect((await screen.findByTestId("machine-fingerprint")).textContent).toBe("K7QF 2MXD 9RTA");
  await user.type(screen.getByTestId("add-machine-description"), "CI box");
  report("approved", "", [old, { ...asking, status: "approved" }]);
  expect((await screen.findByTestId("pair-approved")).textContent).toContain("Waiting for Mini to connect");
  await waitFor(() =>
    expect(client.sentOf("machineDecide")).toEqual([
      { machine: "new", decision: "update", description: "CI box" },
    ]),
  );
  report("online");
  expect((await screen.findByTestId("pair-online")).textContent).toContain("Mini is ready");
  expect(onClose).not.toHaveBeenCalled();
  await user.click(screen.getByTestId("pair-done"));
  expect(onClose).toHaveBeenCalledOnce();
});

test("a pairing that failed says why, asks nothing more, and New Command makes a new code", async () => {
  const { client, report, user } = open();
  await screen.findByTestId("command");
  report("failed", "stopped", [old, asking]);
  expect((await screen.findByTestId("pair-failed")).textContent).toContain("Mini stopped waiting");
  expect(screen.queryByTestId("approve-machine")).toBeNull();
  expect(screen.queryByTestId("pair-command")).toBeNull();
  await user.click(screen.getByTestId("new-command"));
  await waitFor(() => expect(screen.getByTestId("command").textContent).toContain("tiger2"));
  expect(client.sentOf("setupCodeCreate")).toHaveLength(2);
  expect(screen.queryByTestId("pair-expired")).toBeNull();
});
