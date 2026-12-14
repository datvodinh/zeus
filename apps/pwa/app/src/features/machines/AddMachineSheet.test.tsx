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

const legacyCode = () => ({
  code: "tiger#9",
  command: "curl https://x/install | sh -s tiger#9",
  windowsCommand: "irm https://x/install.ps1 | iex; pair tiger#9",
  expiresMs: BigInt(Date.now() + 600_000),
});

function open(
  fleet = fleetView({ machines: [machineVm({ id: "old" })] }),
  client = new FakeClient(),
  code: () => object = legacyCode,
) {
  client.on("setupCodeCreate", () => ({ case: "setupCode", value: code() }));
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
  expect(screen.getByTestId("approve-agents").textContent).toBe("Agents1 of 2");
});

test("Approve and Add sends the chosen agents, sets the description and closes", async () => {
  const { client, onClose, user, join } = open();
  await user.type(await screen.findByTestId("add-machine-description"), "  Builds the site ");
  join(asking);
  await screen.findByTestId("approve-machine");
  await user.click(screen.getByTestId("approve-agents"));
  expect(screen.getByRole("dialog", { name: "Agents" })).toBeTruthy();
  expect(screen.queryByTestId("add-machine-description")).toBeNull();
  await user.click(screen.getByRole("switch", { name: "Codex" }));
  await user.click(screen.getByTestId("sheet-back"));
  expect(screen.getByTestId("approve-agents").textContent).toBe("AgentsAll");
  await user.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "new", decision: "approve", harnesses: ["claude-code", "codex"], role: "" },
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
    { machine: "new", decision: "revoke", harnesses: [], role: "" },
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

// A broker of v1.62 reports the pairing on the code the sheet made (setup_code.updated).
function openFollowing() {
  const client = new FakeClient();
  const code = () => {
    const n = client.sentOf("setupCodeCreate").length;
    return {
      id: `sc${n}`,
      state: "waiting",
      code: `tiger${n}#9`,
      command: `curl https://x/install | sh -s tiger${n}#9`,
      windowsCommand: "",
      expiresMs: BigInt(Date.now() + 600_000),
    };
  };
  const o = open(fleetView({ machines: [machineVm({ id: "old" })] }), client, code);
  const report = (state: string, failure = "", machines = o.client.fleet.machines) =>
    act(() => {
      o.client.fleet = fleetView({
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
      o.client.emit("fleet");
    });
  return { ...o, report };
}

test("the card moves through the stages the broker reports, and Done closes it once the computer is ready", async () => {
  const { client, onClose, user, report } = openFollowing();
  await user.type(await screen.findByTestId("add-machine-description"), "CI box");
  expect(screen.getByTestId("pair-time").textContent).toBe(
    "This command works once, for 10 more minutes. It only connects to this broker.",
  );
  report("joining");
  expect((await screen.findByTestId("pair-joining")).textContent).toContain("Mini is proving its key");
  expect(screen.getByTestId("pair-joining").textContent).toContain("Linux · amd64");
  report("awaiting_approval", "", [machineVm({ id: "old" }), asking]);
  expect((await screen.findByTestId("approve-machine")).textContent).toContain("Mini");
  report("approved", "", [machineVm({ id: "old" }), { ...asking, status: "approved" }]);
  expect((await screen.findByTestId("pair-approved")).textContent).toContain("Waiting for Mini to connect");
  await waitFor(() =>
    expect(client.sentOf("machineDecide")).toEqual([
      { machine: "new", decision: "update", description: "CI box" },
    ]),
  );
  report("online");
  expect((await screen.findByTestId("pair-online")).textContent).toContain("Mini Is Ready");
  expect(screen.queryByText("Fingerprint")).toBeNull();
  expect(onClose).not.toHaveBeenCalled();
  await user.click(screen.getByTestId("pair-done"));
  expect(onClose).toHaveBeenCalledTimes(1);
});

test.each([
  ["code_used", "This Code Was Already Used", false],
  ["approval_timeout", "Mini Stopped Waiting", false],
  ["stopped", "Mini Stopped Waiting", false],
  ["denied", "Mini Was Denied", true],
  ["signature", "It Couldn't Prove Its Key", false],
])("a pairing that failed with %s says so and New Command makes a new code", async (failure, title, done) => {
  const { client, user, report } = openFollowing();
  await screen.findByTestId("command");
  report("failed", failure);
  const card = await screen.findByTestId("pair-failed");
  expect(card.querySelector("h3")?.textContent).toBe(title);
  expect(screen.queryByTestId("pair-command")).toBeNull();
  expect(!!screen.queryByTestId("pair-done")).toBe(done);
  await user.click(screen.getByTestId("new-command"));
  await waitFor(() => expect(screen.getByTestId("command").textContent).toContain("tiger2"));
  expect(client.sentOf("setupCodeCreate")).toHaveLength(2);
  expect(screen.queryByTestId("pair-expired")).toBeNull();
});

test("a computer whose pairing ended is never offered for approval, even while it is still pending", async () => {
  const { report } = openFollowing();
  await screen.findByTestId("command");
  report("failed", "stopped", [machineVm({ id: "old" }), asking]);
  await screen.findByTestId("pair-failed");
  expect(screen.queryByTestId("approve-machine")).toBeNull();
});

test("a code the broker says ran out is replaced, and the card says the copied command expired", async () => {
  const { client, report } = openFollowing();
  await screen.findByTestId("command");
  report("failed", "code_expired");
  expect((await screen.findByTestId("pair-expired")).textContent).toBe(
    "The command you copied before has expired. Use this one.",
  );
  await waitFor(() => expect(screen.getByTestId("command").textContent).toContain("tiger2"));
  expect(client.sentOf("setupCodeCreate")).toHaveLength(2);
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

test("the card shows the fingerprint the computer printed once the broker names it", async () => {
  const { user, report } = openFollowing();
  await screen.findByTestId("command");
  const printed = { ...asking, fingerprint: "K7QF 2MXD 9RTA" };
  report("awaiting_approval", "", [machineVm({ id: "old" }), printed]);
  expect((await screen.findByTestId("machine-fingerprint")).textContent).toBe("Fingerprint K7QF 2MXD 9RTA");
  report("approved", "", [machineVm({ id: "old" }), { ...printed, status: "approved" }]);
  expect((await screen.findByTestId("pair-approved")).textContent).toContain("FingerprintK7QF 2MXD 9RTA");
  report("online");
  expect((await screen.findByTestId("pair-online")).textContent).toContain("FingerprintK7QF 2MXD 9RTA");
  await user.click(screen.getByTestId("pair-done"));
});
