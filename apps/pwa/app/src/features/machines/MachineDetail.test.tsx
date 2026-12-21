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

test("a computer that waits for approval shows the approval page instead of its detail", () => {
  show(machineVm({ status: "pending" }));
  expect(screen.getByTestId("approve-machine")).toBeTruthy();
  expect(screen.queryByTestId("machine-detail")).toBeNull();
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

test("the projects that can use it are listed with their access, and a change is saved at once", async () => {
  const client = new FakeClient();
  renderScreen(<MachineDetail m={machineVm({ id: "m1", name: "mac-mini" })} working={[]} />, {
    client,
    projects: [
      project({ id: "p1", name: "Site", coordinatorMachine: "m1" }),
      project({ id: "p2", name: "Docs", machines: ["m1"], instructions: "Be brief" }),
      project({ id: "p3", name: "Ops", machinesOnce: ["m1"] }),
      project({ id: "p4", name: "Lab" }),
    ],
  });
  const user = userEvent.setup();
  const group = screen.getByTestId("machine-projects");
  expect([...group.querySelectorAll(".mcell")].map((c) => c.textContent)).toEqual([
    "SiteIts coordinator runs hereAlways",
    "DocsAlwaysAlwaysAsk",
    "OpsThis threadAlwaysThis threadAsk",
    "LabAskAlwaysAsk",
  ]);
  await user.selectOptions(screen.getByTestId("access-p4"), "always");
  await user.selectOptions(screen.getByTestId("access-p2"), "ask");
  await waitFor(() => expect(client.sentOf("projectUpdate")).toHaveLength(2));
  expect(client.sentOf("projectUpdate")).toMatchObject([
    { id: "p4", name: "Lab", allowMachines: ["m1"], revokeMachines: [] },
    { id: "p2", name: "Docs", instructions: "Be brief", allowMachines: [], revokeMachines: ["m1"] },
  ]);
  expect(vi.mocked(toast).mock.calls.map((c) => c[0])).toEqual([
    "Lab can always use mac-mini",
    "Docs asks before it uses mac-mini",
  ]);
});
