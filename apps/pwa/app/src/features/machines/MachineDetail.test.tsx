import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { machineVm, threadVm } from "../../test/vm.ts";
import { MachineDetail } from "./MachineDetail.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

type Vm = ReturnType<typeof machineVm>;

function show(
  m: Vm,
  opts: { working?: ReturnType<typeof threadVm>[]; client?: FakeClient; wide?: boolean } = {},
) {
  const client = opts.client ?? new FakeClient();
  renderScreen(<MachineDetail m={m} working={opts.working ?? []} />, {
    client,
    wide: opts.wide,
    projects: [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Docs" })],
  });
  return { client, user: userEvent.setup() };
}

const value = (label: string) =>
  screen.getByText(label, { selector: ".mcell > span:first-child" }).parentElement?.querySelector(".v")
    ?.textContent;

test("a computer that waits for approval shows the approval page instead of its detail", () => {
  show(machineVm({ status: "pending" }));
  expect(screen.getByTestId("approve-machine")).toBeTruthy();
  expect(screen.queryByTestId("machine-detail")).toBeNull();
});

test("an idle computer shows Idle, an offline one Asleep, and its agents by name without script", () => {
  show(machineVm({ harnesses: ["claude-code", "script", "codex", "mystery"] }));
  expect(screen.getByTestId("live-screen").textContent).toBe("Idle");
  expect(value("Agents")).toBe("Claude Code, Codex, mystery");
  expect(value("Sandbox")).toBe("Not on this computer");
});

test("an offline computer with a sandbox says Asleep and Available", () => {
  show(machineVm({ online: false, sandbox: true }));
  expect(screen.getByTestId("live-screen").textContent).toBe("Asleep");
  expect(value("Sandbox")).toBe("Available");
});

test("the threads it works on are listed with their project and open on click", async () => {
  const { user } = show(machineVm(), {
    working: [
      threadVm({ id: "t1", title: "Fix login", project: "p2" }),
      threadVm({ id: "t2", title: "Docs" }),
    ],
  });
  const group = screen.getByText("Working on").parentElement as HTMLElement;
  expect(
    within(group)
      .getAllByRole("button")
      .map((b) => b.textContent),
  ).toEqual(["Fix loginDocs", "DocsSite"]);
  expect(screen.getByTestId("live-screen").textContent).toBe("No screen");
  await user.click(within(group).getByRole("button", { name: /Fix login/ }));
  expect(location.pathname).toBe("/t/t1");
});

test("the script switch sends hostScripts and no agents", async () => {
  const { client, user } = show(machineVm({ id: "m3", hostScripts: true }));
  const sw = screen.getByRole("switch", { name: "Run Outside the Sandbox" });
  expect(sw.getAttribute("aria-checked")).toBe("true");
  await user.click(sw);
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m3", decision: "update", harnesses: [], hostScripts: false },
  ]);
});

test("the wide window writes the script switch in sentence case", () => {
  show(machineVm(), { wide: true });
  expect(screen.getByRole("switch", { name: "Run outside the sandbox" })).toBeTruthy();
});

test.each([
  [machineVm({ role: "computer", desktops: true }), "true", "coordinator"],
  [machineVm({ role: "coordinator", desktops: true }), "false", "computer"],
  [machineVm({ role: "coordinator", desktops: false }), "false", "code"],
])("Runs Threads on %o reads %s and flips the role to %s", async (m, checked, role) => {
  const { client, user } = show({ ...m, harnesses: ["codex"], hostScripts: true });
  const sw = screen.getByRole("switch", { name: "Runs Threads" });
  expect(sw.getAttribute("aria-checked")).toBe(checked);
  await user.click(sw);
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", harnesses: ["codex"], hostScripts: true, role },
  ]);
});

test("a refused change is told in a toast", async () => {
  const client = new FakeClient().fail("machineDecide", "denied", "Only the owner changes access");
  const { user } = show(machineVm(), { client });
  await user.click(screen.getByRole("switch", { name: "Runs Threads" }));
  await user.click(screen.getByRole("switch", { name: "Run Outside the Sandbox" }));
  await waitFor(() => expect(toast).toHaveBeenCalledTimes(2));
  expect(toast).toHaveBeenCalledWith("Only the owner changes access");
});

test("the projects whose coordinator it hosts are listed and open the coordinator's page", async () => {
  const { user } = show(machineVm({ hostedProjects: ["p2", "gone"] }));
  const hosts = screen.getByTestId("machine-hosts");
  expect(
    within(hosts)
      .getAllByRole("button")
      .map((b) => b.textContent),
  ).toEqual(["Docs"]);
  await user.click(within(hosts).getByRole("button"));
  expect(location.pathname).toBe("/p/p2/coordinator");
});

test("a computer that hosts nothing shows no Coordinator For group", () => {
  show(machineVm());
  expect(screen.queryByTestId("machine-hosts")).toBeNull();
});

test("only this computer's unexpired leases are listed, with the time left", async () => {
  const now = Date.now();
  const lease = (machineName: string, mins: number, run: string) => ({
    machineName,
    run,
    expiresMs: BigInt(now + mins * 60_000),
  });
  const client = new FakeClient().on("credentialList", () => ({
    case: "credentials",
    value: {
      credentials: [
        { name: "NPM_TOKEN", leases: [lease("Studio", 12, "r1"), lease("Other", 30, "r2")] },
        { name: "AWS", leases: [lease("Studio", -1, "r3"), lease("Studio", 180, "r4")] },
      ],
    },
  }));
  show(machineVm({ name: "Studio" }), { client });
  const group = (await screen.findByText("Leased now")).parentElement as HTMLElement;
  expect([...group.querySelectorAll(".mcell")].map((c) => c.textContent)).toEqual([
    "NPM_TOKEN12 min left",
    "AWS3 h left",
  ]);
});

test("Remove asks first: Cancel backs out, the named button revokes and returns to Machines", async () => {
  const { client, user } = show(machineVm({ id: "m3", name: "Studio" }));
  await user.click(screen.getByTestId("remove"));
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByTestId("remove-confirm")).toBeNull();
  expect(client.sentOf("machineDecide")).toEqual([]);
  await user.click(screen.getByTestId("remove"));
  expect(screen.getByTestId("remove-confirm").textContent).toBe("Remove Studio");
  await user.click(screen.getByTestId("remove-confirm"));
  expect(client.sentOf("machineDecide")).toEqual([{ machine: "m3", decision: "revoke", harnesses: [] }]);
  await waitFor(() => expect(location.pathname).toBe("/machines"));
});

test("the Screen group the shell hands in sits under the live picture, before Working on", () => {
  const client = new FakeClient();
  renderScreen(
    <MachineDetail
      m={machineVm({ desktops: true })}
      working={[threadVm({ title: "Fix login" })]}
      screens={<div data-testid="screen-slot" />}
    />,
    { client },
  );
  const col = screen.getByTestId("screen-slot").parentElement as HTMLElement;
  const order = [...col.children].map((e) => e.getAttribute("data-testid") ?? e.className);
  expect(order.indexOf("screen-slot")).toBe(1);
});
