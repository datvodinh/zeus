import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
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
const items = () => [...screen.getByTestId("machine-menu").querySelectorAll("[role=menuitem]")];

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
    "1 commandNodeDBIdle",
    "0 commandsNodeDB2Asleep",
    "1 projectCoordinatorHost1 project",
    "2 projectsCoordinatorHost22 projects",
    "0 projectsCoordinatorHost3Asleep",
  ]);
});

test("a computer with a working thread shows that thread's screen, or the art for a code thread with no terminal yet", () => {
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
  expect(mini?.textContent).toBe("MiniWorking");
  expect(within(mini as HTMLElement).getByTestId("cover-art")).toBeTruthy();
  expect(c.screens()).toEqual(["r"]);
});

test("on the phone the page is a tab: a centered title, no Back, and a plus that opens the sheet", async () => {
  const user = userEvent.setup();
  history.replaceState(null, "", "/machines");
  const c = renderScreen(<MachinesScreen />, { client: client() });
  expect(screen.getByTestId("title").className).toBe("t-hl");
  expect(screen.queryByLabelText("Search")).toBeNull();
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Settings" })).toBeNull();
  await user.click(screen.getByTestId("add-machine"));
  expect((await screen.findByTestId("command")).textContent).toBe("curl x | sh -s tiger#1");
  expect(c.sentOf("setupCodeCreate")).toEqual([{ name: "", role: "computer" }]);
  await user.click(screen.getByTestId("sheet-close"));
  expect(screen.queryByTestId("add-machine-sheet")).toBeNull();
  expect(location.pathname).toBe("/machines");
});

test.each([
  [machineVm({ activity: "work" }), "Working", "machine-detail"],
  [machineVm(), "Idle", "machine-detail"],
  [machineVm({ online: false }), "Asleep", "machine-detail"],
  [machineVm({ role: "capability" }), "Node · Idle", "node-detail"],
  [machineVm({ role: "coordinator", hostedProjects: ["p1"] }), "Coordinator · 1 project", "machine-detail"],
  [machineVm({ role: "coordinator", online: false }), "Coordinator · Asleep", "machine-detail"],
  [machineVm({ role: "capability", status: "pending" }), "Node · Waiting for approval", "approve-machine"],
  [machineVm({ status: "pending" }), "Waiting for approval", "approve-machine"],
])("the page of %o is headed %s and shows its %s", (m, sub, body) => {
  renderScreen(<MachinesScreen id={m.id} />, { client: client([m]), wide: true });
  expect(screen.getByTestId("title").textContent).toBe("Studio");
  expect(screen.getByTestId("title").parentElement?.querySelector("small")?.textContent).toBe(sub);
  expect(screen.getByTestId(body)).toBeTruthy();
  expect(screen.queryByTestId("machines-grid")).toBeNull();
});

test("a right-click on a machine's tile opens its menu: Open, and its editor for a computer that runs threads", async () => {
  const { ContextMenuHost } = await import("../../components/menu/ContextMenu.tsx");
  const { fireEvent } = await import("@testing-library/react");
  renderScreen(
    <>
      <MachinesScreen />
      <ContextMenuHost />
    </>,
    {
      wide: true,
      client: client([
        machineVm({ id: "w1", name: "Studio" }),
        machineVm({ id: "c1", name: "Host", role: "coordinator" }),
      ]),
    },
  );
  const [worker, host] = screen.getAllByTestId("machine-card");
  fireEvent.contextMenu(host as HTMLElement);
  expect(items().map((i) => i.textContent)).toEqual(["Open"]);
  fireEvent.contextMenu(worker as HTMLElement);
  expect(items().map((i) => i.textContent)).toEqual(["Open", "Open in Editor"]);
  await userEvent.click(screen.getByTestId("hold-edit-machine"));
  expect(location.pathname).toBe("/machines/w1/editor");
});
