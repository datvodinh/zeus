import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { PairScreen } from "./PairScreen.tsx";

const code = {
  code: "wolf-7#abcdef",
  command: "curl https://b.test/i | sh -s wolf-7#abcdef",
  windowsCommand: "irm https://b.test/i.ps1 | iex; pair wolf-7#abcdef",
  expiresMs: BigInt(Date.now() + 600000),
};

const codes = () => new FakeClient().on("setupCodeCreate", () => ({ case: "setupCode", value: code }));

const owner = (passkeys: number) => ({
  auth: {
    setup: false,
    signedIn: true,
    name: "Dana",
    passkeys,
    providers: { email: false, github: false, apple: false },
  },
  refresh: async () => {},
});

function show(machines: ReturnType<typeof machineVm>[] = [], client = codes(), passkeys = 0) {
  client.fleet = fleetView({ machines });
  const onBack = vi.fn();
  const onContinue = vi.fn();
  const onSkip = vi.fn();
  const auth = owner(passkeys);
  renderScreen(
    <AuthContext.Provider value={auth}>
      <PairScreen onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </AuthContext.Provider>,
    { client },
  );
  return { client, onBack, onContinue, onSkip };
}
const waiting = machineVm({
  id: "m2",
  name: "Mini",
  status: "pending",
  os: "linux",
  arch: "amd64",
  harnesses: ["claude-code", "codex", "script"],
});

test("with no computer yet: the command with its code word marked, waiting, and Skip, which leaves onboarding", async () => {
  const { client, onContinue, onSkip, onBack } = show();
  await waitFor(() => expect(screen.getByTestId("command").textContent).toContain("wolf-7"));
  expect(screen.getByTestId("command").querySelector("b")?.textContent).toBe("wolf-7");
  expect(client.sentOf("setupCodeCreate")).toEqual([{ name: "", role: "computer" }]);
  expect(screen.getByTestId("pair-waiting").textContent).toBe("Waiting for your computer");
  await userEvent.click(screen.getByTestId("skip"));
  expect(onSkip).toHaveBeenCalledTimes(1);
  expect(onContinue).not.toHaveBeenCalled();
  await userEvent.click(screen.getByTestId("back"));
  expect(onBack).toHaveBeenCalledTimes(1);
});

test("Windows gets its own command", async () => {
  show();
  await waitFor(() => expect(screen.getByTestId("command").textContent).toContain("curl"));
  await userEvent.click(screen.getByRole("tab", { name: "Windows" }));
  expect(screen.getByTestId("command").textContent).toContain("irm https://b.test/i.ps1");
});

test("Copy Command is off until the command is there, then copies it and says Copied", async () => {
  const writeText = vi.fn(() => Promise.resolve());
  vi.stubGlobal("navigator", { platform: "MacIntel", clipboard: { writeText } });
  show();
  const copy = screen.getByTestId<HTMLButtonElement>("copy-command");
  expect(copy.disabled).toBe(true);
  await waitFor(() => expect(copy.disabled).toBe(false));
  await userEvent.click(copy);
  expect(writeText).toHaveBeenCalledWith(code.command);
  await waitFor(() => expect(copy.textContent).toBe("Copied"));
});

test("a broker that will not make a code says why", async () => {
  show([], new FakeClient().fail("setupCodeCreate", "denied", "Only the owner pairs computers"));
  expect((await screen.findByTestId("pair-error")).textContent).toBe("Only the owner pairs computers");
  expect(screen.getByTestId<HTMLButtonElement>("copy-command").disabled).toBe(true);
});

test("a computer that asks to join replaces the command with its name, system and choices", () => {
  show([waiting]);
  const ask = screen.getByTestId("approve-machine");
  expect(ask.textContent).toContain("Mini");
  expect(ask.textContent).toContain("amd64");
  expect(screen.queryByTestId("pair-command")).toBeNull();
  expect(within(screen.getByTestId("approve-agents")).getByText(/of/).textContent).toBe("1 of 2");
});

test("Approve and Add sends the agents that are on, never scripts or the ones left off", async () => {
  const { client } = show([waiting]);
  await userEvent.click(screen.getByTestId("approve-add"));
  await waitFor(() =>
    expect(client.sentOf("machineDecide")).toEqual([
      { machine: "m2", decision: "approve", harnesses: ["claude-code"], role: "" },
    ]),
  );
});

test("the Agents page switches agents on and off, and Back returns to the computer", async () => {
  const { client, onBack } = show([waiting]);
  await userEvent.click(screen.getByTestId("approve-agents"));
  expect(screen.getByRole("heading").textContent).toBe("Agents");
  expect(screen.queryByTestId("skip")).toBeNull();
  const switches = screen.getAllByRole("switch");
  expect(switches.map((s) => s.getAttribute("aria-checked"))).toEqual(["true", "false"]);
  await userEvent.click(switches[1] as HTMLElement);
  await userEvent.click(switches[0] as HTMLElement);
  await userEvent.click(screen.getByTestId("back"));
  expect(onBack).not.toHaveBeenCalled();
  expect(screen.getByRole("heading").textContent).toBe("Pair a Computer");
  await userEvent.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(client.sentOf("machineDecide")[0]?.harnesses).toEqual(["codex"]));
});

test("a computer that runs no threads joins as a coordinator host", async () => {
  const { client } = show([waiting]);
  await userEvent.click(screen.getByRole("switch", { name: "Runs Threads" }));
  await userEvent.click(screen.getByTestId("approve-add"));
  await waitFor(() => expect(client.sentOf("machineDecide")[0]?.role).toBe("coordinator"));
});

test("Reject revokes it with no agents", async () => {
  const { client } = show([waiting]);
  await userEvent.click(screen.getByTestId("reject"));
  await waitFor(() =>
    expect(client.sentOf("machineDecide")).toEqual([
      { machine: "m2", decision: "revoke", harnesses: [], role: "" },
    ]),
  );
});

test("a refused approval is shown over the buttons", async () => {
  show([waiting], codes().fail("machineDecide", "denied", "Confirm with your passkey first"));
  await userEvent.click(screen.getByTestId("approve-add"));
  expect((await screen.findByTestId("pair-error")).textContent).toBe("Confirm with your passkey first");
});

test("once a computer is approved and none waits: it is listed, Skip is gone and Continue moves on", async () => {
  const { client, onContinue } = show([waiting]);
  client.fleet = fleetView({ machines: [{ ...waiting, status: "approved" }] });
  client.emit("fleet");
  await userEvent.click(await screen.findByTestId("continue"));
  expect(onContinue).toHaveBeenCalledTimes(1);
  expect(screen.getByTestId("pair").textContent).toContain("Mini");
  expect(screen.queryByTestId("skip")).toBeNull();
  expect(screen.queryByTestId("pair-command")).toBeNull();
});

test("an owner with a passkey approves with it", () => {
  show([waiting], codes(), 1);
  expect(screen.getByTestId("approve-add").textContent).toBe("Approve with Passkey");
});

test("the ready card shows the fingerprint the computer printed while it paired", async () => {
  const client = new FakeClient().on("setupCodeCreate", () => ({
    case: "setupCode",
    value: { ...code, id: "sc1", state: "waiting" },
  }));
  show([], client);
  await waitFor(() => expect(screen.getByTestId("command").textContent).toContain("wolf-7"));
  act(() => {
    client.fleet = fleetView({
      machines: [{ ...waiting, status: "approved", fingerprint: "K7QF 2MXD 9RTA" }],
      setupCodes: [
        {
          id: "sc1",
          state: "online",
          failure: "",
          expiresMs: Date.now() + 600_000,
          machine: "m2",
          machineName: "Mini",
          os: "linux",
          arch: "amd64",
        },
      ],
    });
    client.emit("fleet");
  });
  const card = await screen.findByTestId("pair-online");
  expect(card.textContent).toContain("Mini Is Ready");
  expect(card.textContent).toContain("FingerprintK7QF 2MXD 9RTA");
});
