import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen, wrapper } from "../../test/render.tsx";
import { chatView, fleetView, machineVm, threadView, threadVm } from "../../test/vm.ts";
import { MachinesScreen } from "./MachinesScreen.tsx";

function client(machines = [machineVm()]): FakeClient {
  const c = new FakeClient()
    .on("machineList", () => ({ case: "machines", value: { machines: [] } }))
    .on("credentialList", () => ({ case: "credentials", value: { credentials: [] } }))
    .on("nodeCalls", () => ({ case: "nodeCalls", value: { calls: [] } }))
    .on("setupCodeCreate", () => ({
      case: "setupCode",
      value: { code: "tiger#1", command: "curl x | sh -s tiger#1", expiresMs: BigInt(Date.now() + 600_000) },
    }));
  c.fleet = fleetView({ machines });
  return c;
}

const cards = () => screen.getAllByTestId("machine-card").map((c) => c.textContent);

test("the grid shows each computer with its environment and state, and leaves out removed ones", () => {
  renderScreen(<MachinesScreen />, {
    client: client([
      machineVm({ id: "m1", name: "Studio", env: "dev", activity: "work" }),
      machineVm({ id: "m2", name: "Mini", env: "staging" }),
      machineVm({ id: "m3", name: "Rack", env: "prod", online: false }),
      machineVm({ id: "m4", name: "New", env: "qa", status: "pending" }),
      machineVm({ id: "m5", name: "Gone", status: "revoked" }),
    ]),
  });
  expect(cards()).toEqual([
    "IdleStudioDev · Working",
    "IdleMiniStaging · Ready",
    "AsleepRackProd · Asleep",
    "IdleNewqa · Waiting for approval",
  ]);
});

test("a node shows its command count and a coordinator its projects", () => {
  renderScreen(<MachinesScreen />, {
    client: client([
      machineVm({
        id: "n1",
        name: "DB",
        role: "capability",
        commands: [{ name: "q", signature: "q(sql)", write: false }],
      }),
      machineVm({ id: "n2", name: "DB2", role: "capability", online: false }),
      machineVm({ id: "c1", name: "Host", role: "coordinator", hostedProjects: ["p1"] }),
      machineVm({ id: "c2", name: "Host2", role: "coordinator", hostedProjects: ["p1", "p2"] }),
      machineVm({ id: "c3", name: "Host3", role: "coordinator", online: false }),
    ]),
  });
  expect(cards()).toEqual([
    "1 commandNodeDBDev · Idle",
    "0 commandsNodeDB2Dev · Asleep",
    "1 projectCoordinatorHost1 project",
    "2 projectsCoordinatorHost22 projects",
    "0 projectsCoordinatorHost3Asleep",
  ]);
});

test("a computer with a working thread shows that thread's screen, or No screen for a code thread", () => {
  const c = client([machineVm({ id: "m1", name: "Studio" }), machineVm({ id: "m2", name: "Mini" })]);
  c.chats.set("p1", chatView({ threads: [threadVm({ id: "t1" }), threadVm({ id: "t2" })] }));
  const run = { id: "r", machineName: "", state: "", harness: "", model: "", startedMs: 0, endedMs: 0 };
  c.threads.set(
    "t1",
    threadView({
      runs: [{ ...run, machine: "m1" }],
      screen: { run: "r", live: true, driving: "agent", caption: "Editing" },
    }),
  );
  c.threads.set("t2", threadView({ runs: [{ ...run, machine: "m2" }] }));
  renderScreen(<MachinesScreen />, { client: c });
  const [studio, mini] = screen.getAllByTestId("machine-card");
  expect(within(studio as HTMLElement).getByTestId("live-screen").textContent).toBe("Editing");
  expect(mini?.textContent).toBe("No screenMiniDev · Ready");
  expect(c.screens()).toEqual(["r"]);
});

test("a card opens the computer's page", async () => {
  const user = userEvent.setup();
  renderScreen(<MachinesScreen />, { client: client([machineVm({ id: "m7" })]) });
  await user.click(screen.getByTestId("machine-card"));
  expect(location.pathname).toBe("/machines/m7");
});

test("on the phone the page has a large title, Back to Settings and a plus that opens the sheet", async () => {
  const user = userEvent.setup();
  history.replaceState(null, "", "/machines");
  const c = renderScreen(<MachinesScreen />, { client: client() });
  expect(screen.getByTestId("title").className).toBe("t-lt");
  expect(screen.queryByLabelText("Search")).toBeNull();
  await user.click(screen.getByTestId("add-machine"));
  expect((await screen.findByTestId("command")).textContent).toBe("curl x | sh -s tiger#1");
  expect(c.sentOf("setupCodeCreate")).toEqual([{ name: "", role: "computer", env: "dev" }]);
  await user.click(screen.getByTestId("sheet-close"));
  expect(screen.queryByTestId("add-machine-sheet")).toBeNull();
  expect(location.pathname).toBe("/machines");
  await user.click(screen.getByRole("button", { name: "Settings" }));
  expect(location.pathname).toBe("/settings");
});

test("the wide window filters the grid by name, whatever the case", async () => {
  const user = userEvent.setup();
  renderScreen(<MachinesScreen />, {
    client: client([machineVm({ id: "m1", name: "Studio" }), machineVm({ id: "m2", name: "Mini" })]),
    wide: true,
  });
  expect(screen.getByTestId("add-machine").textContent).toBe("Add a Machine");
  await user.type(screen.getByLabelText("Search"), "MIN");
  expect(cards()).toEqual(["IdleMiniDev · Ready"]);
});

test("the address /machines/new opens the sheet, and closing it returns to the list in place", async () => {
  const user = userEvent.setup();
  history.replaceState(null, "", "/machines/new");
  const before = history.length;
  renderScreen(<MachinesScreen adding />, { client: client() });
  await user.click(screen.getByTestId("sheet-close"));
  expect(screen.queryByTestId("add-machine-sheet")).toBeNull();
  expect(location.pathname).toBe("/machines");
  expect(history.length).toBe(before);
});

test("a press of the plus outside the page opens the sheet; a count found on opening does not", () => {
  const { Wrap } = wrapper({ client: client() });
  const view = render(<MachinesScreen addPress={1} />, { wrapper: Wrap });
  expect(screen.queryByTestId("add-machine-sheet")).toBeNull();
  view.rerender(<MachinesScreen addPress={2} />);
  expect(screen.getByTestId("add-machine-sheet")).toBeTruthy();
});

test.each([
  [machineVm({ env: "staging", activity: "work" }), "Staging · working", "machine-detail"],
  [machineVm({ env: "dev" }), "Dev · idle", "machine-detail"],
  [machineVm({ env: "qa", online: false }), "qa · asleep", "machine-detail"],
  [machineVm({ role: "capability", env: "prod" }), "Node · Prod", "node-detail"],
  [machineVm({ role: "coordinator", hostedProjects: ["p1"] }), "Coordinator · 1 project", "machine-detail"],
  [machineVm({ role: "coordinator", online: false }), "Coordinator · Asleep", "machine-detail"],
  [machineVm({ role: "capability", status: "pending" }), "Node · Dev", "approve-machine"],
  [machineVm({ status: "pending" }), "Dev · idle", "approve-machine"],
])("the page of %o is headed %s and shows its %s", (m, sub, body) => {
  renderScreen(<MachinesScreen id={m.id} />, { client: client([m]), wide: true });
  expect(screen.getByTestId("title").textContent).toBe("Studio");
  expect(screen.getByTestId("title").parentElement?.querySelector("small")?.textContent).toBe(sub);
  expect(screen.getByTestId(body)).toBeTruthy();
  expect(screen.queryByTestId("machines-grid")).toBeNull();
});

test("an id that is no computer falls back to the grid", () => {
  renderScreen(<MachinesScreen id="nope" />, { client: client() });
  expect(screen.getByTestId("machines-grid")).toBeTruthy();
});

test("a computer's page goes Back to Machines", async () => {
  const user = userEvent.setup();
  renderScreen(<MachinesScreen id="m1" />, { client: client() });
  await user.click(screen.getByRole("button", { name: "Machines" }));
  expect(location.pathname).toBe("/machines");
});
