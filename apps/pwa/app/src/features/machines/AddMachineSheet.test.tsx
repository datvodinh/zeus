import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { AddMachineSheet } from "./AddMachineSheet.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

function open(fleet = fleetView({ machines: [machineVm({ id: "old" })] }), client = new FakeClient()) {
  client.on("setupCodeCreate", () => ({
    case: "setupCode",
    value: {
      code: "tiger#9",
      command: "curl https://x/install | sh -s tiger#9",
      windowsCommand: "irm https://x/install.ps1 | iex; pair tiger#9",
      expiresMs: BigInt(Date.now() + 600_000),
    },
  }));
  client.fleet = fleet;
  const user = userEvent.setup();
  const onClose = vi.fn();
  renderScreen(<AddMachineSheet onClose={onClose} />, { client });
  const join = (m: ReturnType<typeof machineVm>) =>
    act(() => {
      client.fleet = fleetView({ machines: [...client.fleet.machines.filter((x) => x.id !== m.id), m] });
      client.emit("fleet");
    });
  return { client, onClose, user, join };
}

const asking = machineVm({
  id: "new",
  name: "Mini",
  status: "pending",
  os: "linux",
  arch: "amd64",
  env: "staging",
  harnesses: ["claude-code", "codex", "script"],
});

test("shows the pairing command with its code word, waits, and copies the command", async () => {
  const { user } = open();
  const cmd = await screen.findByTestId("command");
  expect(cmd.textContent).toBe("curl https://x/install | sh -s tiger#9");
  expect(cmd.querySelector("b")?.textContent).toBe("tiger");
  expect(screen.getByTestId("pair-waiting").textContent).toBe("Waiting for your computer");
  expect(screen.getByTestId("copy-command").textContent).toBe("Copy Command");
  await user.click(screen.getByTestId("copy-command"));
  await waitFor(() => expect(screen.getByTestId("copy-command").textContent).toBe("Copied"));
  expect(await navigator.clipboard.readText()).toBe("curl https://x/install | sh -s tiger#9");
});

test("the Windows tab shows the Windows command", async () => {
  const { user } = open();
  await screen.findByText(/curl/);
  await user.click(screen.getByRole("tab", { name: "Windows" }));
  expect(screen.getByTestId("command").textContent).toBe("irm https://x/install.ps1 | iex; pair tiger#9");
});

test("Copy is disabled and the broker's reason shown when no code could be made", async () => {
  const client = new FakeClient();
  client.fleet = fleetView();
  client.fail("setupCodeCreate", "denied", "Sign in again to add a machine");
  renderScreen(<AddMachineSheet onClose={() => {}} />, { client });
  expect(screen.getByTestId<HTMLButtonElement>("copy-command").disabled).toBe(true);
  expect((await screen.findByTestId("pair-error")).textContent).toBe("Sign in again to add a machine");
  expect(screen.getByTestId("command").textContent).toBe("");
  expect(screen.getByTestId<HTMLButtonElement>("copy-command").disabled).toBe(true);
});

test("a computer that asks to join replaces the command with its approval page", async () => {
  const { join } = open();
  await screen.findByTestId("command");
  join(asking);
  const page = await screen.findByTestId("approve-machine");
  expect(page.querySelector(".askcell")?.textContent).toBe("MiniLinux · amd64");
  expect(screen.queryByTestId("pair-command")).toBeNull();
  expect(screen.getByRole("tab", { name: "Staging" }).getAttribute("aria-selected")).toBe("true");
  expect(screen.getByTestId("approve-agents").textContent).toBe("Agents1 of 2");
});

test("Approve and Add sends the chosen environment and agents, sets the description and closes", async () => {
  const { client, onClose, user, join } = open();
  await user.type(await screen.findByTestId("add-machine-description"), "  Builds the site ");
  join(asking);
  await screen.findByTestId("approve-machine");
  await user.click(screen.getByRole("tab", { name: "Prod" }));
  await user.click(screen.getByTestId("approve-agents"));
  expect(screen.getByRole("dialog", { name: "Agents" })).toBeTruthy();
  expect(screen.queryByTestId("add-machine-description")).toBeNull();
  await user.click(screen.getByRole("switch", { name: "Codex" }));
  await user.click(screen.getByTestId("sheet-back"));
  expect(screen.getByTestId("approve-agents").textContent).toBe("AgentsAll");
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "new", decision: "approve", env: "prod", harnesses: ["claude-code", "codex"], role: "" },
    { machine: "new", decision: "update", description: "Builds the site" },
  ]);
  expect(toast).toHaveBeenCalledWith("Mini is ready");
});

test("with Runs Threads off the computer is approved as a coordinator host", async () => {
  const { client, user, join } = open();
  await screen.findByTestId("command");
  join(asking);
  await user.click(await screen.findByRole("switch", { name: "Runs Threads" }));
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(client.sentOf("machineDecide")).toHaveLength(1));
  expect(client.sentOf("machineDecide")[0]).toMatchObject({ decision: "approve", role: "coordinator" });
});

test("Reject revokes the computer with nothing granted and keeps the sheet", async () => {
  const { client, onClose, user, join } = open();
  await screen.findByTestId("command");
  join(asking);
  await user.click(await screen.findByTestId("reject"));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "new", decision: "revoke", env: "", harnesses: [], role: "" },
  ]);
  expect(onClose).not.toHaveBeenCalled();
  expect(toast).not.toHaveBeenCalled();
});

test("a refused approval shows the reason over the buttons and keeps the sheet", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Confirm with your passkey first");
  const { onClose, user, join } = open(undefined, client);
  await screen.findByTestId("command");
  join(asking);
  await user.click(await screen.findByTestId("approve-add"));
  expect((await screen.findByTestId("pair-error")).textContent).toBe("Confirm with your passkey first");
  expect(onClose).not.toHaveBeenCalled();
});

test("a computer approved elsewhere (the Inbox) closes the sheet and still gets its description", async () => {
  const { client, onClose, user, join } = open();
  await user.type(await screen.findByTestId("add-machine-description"), "CI box");
  join(asking);
  await screen.findByTestId("approve-machine");
  join({ ...asking, status: "approved" });
  await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "new", decision: "update", description: "CI box" },
  ]);
});

test("without a description nothing is sent when the new computer is approved", async () => {
  const { client, onClose, join } = open();
  await screen.findByTestId("command");
  join({ ...asking, status: "approved" });
  await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  expect(client.sentOf("machineDecide")).toEqual([]);
});

test("a sheet opened before the fleet loaded does not take a computer already there for the new one", async () => {
  const { onClose, join } = open(fleetView({ loaded: false }));
  await screen.findByTestId("command");
  await act(() => Promise.resolve());
  join(machineVm({ id: "old" }));
  expect(onClose).not.toHaveBeenCalled();
  expect(screen.getByTestId("pair-command")).toBeTruthy();
});

test("Close and Escape close the sheet", async () => {
  const { onClose, user } = open();
  await user.click(screen.getByTestId("sheet-close"));
  await user.keyboard("{Escape}");
  expect(onClose).toHaveBeenCalledTimes(2);
});
