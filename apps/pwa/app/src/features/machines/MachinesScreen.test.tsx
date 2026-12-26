import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { takeToastAction } from "../../lib/toast.ts";
import { machine } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen, type Shell } from "../../test/render.tsx";
import { chatView, desktopVm, fleetView, machineVm, threadView, threadVm } from "../../test/vm.ts";
import { MachineScreen } from "./MachineScreen.tsx";
import { MachinesScreen } from "./MachinesScreen.tsx";

afterEach(() => {
  clearLater();
  history.replaceState(null, "", "/");
});

function client(machines: MachineVm[] = [machineVm()], infos: Machine[] = [machine()]): FakeClient {
  const c = new FakeClient()
    .on("machineList", () => ({ case: "machines", value: { machines: infos } }))
    .on("credentialList", () => ({ case: "credentials", value: { credentials: [] } }));
  c.fleet = fleetView({ machines });
  return c;
}

const tiles = () => screen.getAllByTestId("machine-card");
const menu = () => within(screen.getByTestId("machine-menu")).getAllByRole("menuitem");
const kept = (state: string) => machine({ screen: { snapshots: { state } } });

const run = {
  id: "r",
  machine: "m1",
  machineName: "",
  state: "",
  harness: "",
  model: "",
  startedMs: 0,
  endedMs: 0,
};

test("a machine at work shows that thread's screen, any other the picture it keeps", () => {
  const c = client(
    [machineVm(), machineVm({ id: "m2", name: "Mini" })],
    [kept("on"), machine({ id: "m2", screen: { snapshots: { state: "on" } } })],
  );
  c.chats.set("p1", chatView({ threads: [threadVm({ title: "Fix the button", active: true })] }));
  c.threads.set(
    "t1",
    threadView({ runs: [run], screen: { run: "r", live: true, driving: "agent", caption: "" } }),
  );
  renderScreen(<MachinesScreen />, { client: c });
  expect(tiles().map((t) => within(t).getByTestId("machine-line").textContent)).toEqual([
    "Fix the button",
    "Free",
  ]);
  expect(c.screens()).toEqual(["r"]);
  act(() => c.pushFrame({ run: "r", url: "data:image/jpeg;base64,AA", width: 1280, height: 800, frame: 1 }));
  expect(within(tiles()[0] as HTMLElement).getByTestId("live-screen")).toBeTruthy();
  expect(within(tiles()[0] as HTMLElement).getByTestId("glass").dataset.mood).toBe("think");
});

test("a machine's tile opens it, its screen and its editor, and turns its picture off", async () => {
  const info = machine({ editor: true, screen: { snapshots: { state: "on" } } });
  const c = client([machineVm({ hostOn: true })], [info]);
  c.fleet.desktops = [desktopVm({ kind: "host" })];
  renderScreen(<MachinesScreen />, { client: c, wide: true });
  await waitFor(() => {
    fireEvent.contextMenu(tiles()[0] as HTMLElement);
    expect(menu().map((i) => i.textContent)).toEqual([
      "Open",
      "Open Screen",
      "Open in Editor",
      "Turn Off Screen Picture",
    ]);
  });
  await userEvent.click(screen.getByTestId("machine-pictures"));
  expect(c.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", harnesses: [], screenSnapshots: false },
  ]);
  fireEvent.contextMenu(tiles()[0] as HTMLElement);
  await userEvent.click(screen.getByTestId("hold-open-screen"));
  expect(location.pathname).toBe("/machines/m1/desktops/d1");
});

test("a coordinator or a machine that is off offers no editor", () => {
  const info = [machine({ editor: true }), machine({ id: "m2", editor: true })];
  const c = client([machineVm({ role: "coordinator" }), machineVm({ id: "m2", online: false })], info);
  renderScreen(<MachinesScreen />, { client: c });
  for (const t of tiles()) {
    fireEvent.contextMenu(t);
    expect(menu().map((i) => i.textContent)).toEqual(["Open"]);
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "Escape" });
  }
});

test("without a machine the page offers to add one", async () => {
  renderScreen(<MachinesScreen />, { client: client([], []) });
  await userEvent.click(screen.getByTestId("add-machine-zero"));
  expect(await screen.findByTestId("add-machine-sheet")).toBeTruthy();
  await userEvent.click(screen.getByTestId("sheet-close"));
  expect(screen.queryByTestId("add-machine-sheet")).toBeNull();
});

function open(m: MachineVm, over: Shell & { part?: string; info?: Machine } = {}) {
  const { part, info = machine(), ...shell } = over;
  return renderScreen(<MachineScreen id={m.id} part={part} />, {
    client: client([m], [info]).on("nodeCalls", () => ({ case: "nodeCalls", value: { calls: [] } })),
    ...shell,
  });
}

test.each<["ready" | "off", boolean, string]>([
  ["ready", true, "Take Control"],
  ["off", true, "Open Screen"],
  ["ready", false, "Open Screen"],
])("with its own screen %s and an agent at work %s, the page offers %s", (state, working, words) => {
  const m = machineVm({ hostOn: true });
  const c = client([m]);
  c.fleet.desktops = [desktopVm({ id: "host:m1", kind: "host", state })];
  if (working) {
    c.chats.set("p1", chatView({ threads: [threadVm({ active: true })] }));
    c.threads.set("t1", threadView({ runs: [run] }));
  }
  renderScreen(<MachineScreen id="m1" />, { client: c });
  expect(screen.getByTestId("machine-screen").textContent).toBe(words);
});

test.each([
  [machineVm(), "machine-detail"],
  [machineVm({ role: "coordinator" }), "machine-detail"],
  [machineVm({ role: "capability" }), "node-detail"],
  [machineVm({ status: "pending" }), "machine-waiting"],
])("the page of %o is its %s", (m, body) => {
  open(m);
  expect(screen.getByTestId(body)).toBeTruthy();
});

test("a machine that was removed has no page", () => {
  open(machineVm({ status: "revoked" }));
  expect(screen.queryByTestId("machine-detail")).toBeNull();
  expect(screen.getByTestId("gone").textContent).toContain("Machine");
});

async function remove() {
  await userEvent.click(screen.getByTestId("machine-more"));
  await userEvent.click(screen.getByTestId("remove"));
  await userEvent.click(screen.getByTestId("remove-confirm"));
}

test("removing asks once, leaves the page, and is sent only when its Undo is over", async () => {
  localStorage.setItem("e2eUndoSeconds", "0.01");
  history.replaceState(null, "", "/machines/m1");
  const c = client();
  const both = (
    <>
      <MachinesScreen />
      <MachineScreen id="m1" />
    </>
  );
  renderScreen(both, { client: c });
  localStorage.setItem("e2eUndoSeconds", "60");
  await remove();
  expect(location.pathname).toBe("/machines");
  expect(screen.queryByTestId("machine-card")).toBeNull();
  act(() => void takeToastAction());
  expect(screen.getByTestId("machine-card")).toBeTruthy();
  localStorage.setItem("e2eUndoSeconds", "0.01");
  await remove();
  await waitFor(() =>
    expect(c.sentOf("machineDecide")).toEqual([{ machine: "m1", decision: "revoke", harnesses: [] }]),
  );
  localStorage.removeItem("e2eUndoSeconds");
});

test("Runs threads turns a machine into one that only runs projects, and back", async () => {
  const c = open(machineVm({ desktops: true, harnesses: ["codex"] }));
  await userEvent.click(screen.getByTestId("runs-threads"));
  expect(c.sentOf("machineDecide")[0]).toEqual({ machine: "m1", decision: "update", role: "coordinator" });
});

test.each([
  [[], [], "Ask"],
  [["m1"], [], "1 of 2"],
  [["m1"], ["m1"], "All"],
])("projects that may always use it (%j, %j) read %s", (a, b, want) => {
  const projects = [project({ id: "p1", machines: a }), project({ id: "p2", machines: b })];
  open(machineVm(), { projects });
  expect(screen.getByTestId("machine-reach").textContent).toBe(`Projects${want}`);
});

test("a project that runs on the machine keeps its access; any other can be given or taken", async () => {
  const projects = [
    project({ id: "p1", name: "Site", coordinatorMachine: "m1" }),
    project({ id: "p2", name: "Api", machines: ["m1"] }),
  ];
  const c = open(machineVm(), { projects, part: "projects" });
  expect(screen.getByTestId("access-p1").textContent).toContain("Runs hereAlways");
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Api access" }), "ask");
  expect(c.sentOf("projectUpdate")).toEqual([
    expect.objectContaining({ id: "p2", allowMachines: [], revokeMachines: ["m1"] }),
  ]);
});

test("a label needs a key and a value, and one the broker refuses goes back", async () => {
  const info = machine({ labels: ["gpu=yes"] });
  const c = open(machineVm(), { part: "details", info });
  await screen.findByTestId("machine-label");
  const add = screen.getByTestId("machine-label-add");
  await userEvent.type(add, "fast{Enter}");
  expect(c.sentOf("machineDecide")).toEqual([]);
  c.fail("machineDecide", "invalid", "Too many labels.");
  await userEvent.clear(add);
  await userEvent.type(add, "os=mac{Enter}");
  expect(c.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", labels: { labels: ["gpu=yes", "os=mac"] } },
  ]);
  await waitFor(() => expect(screen.getAllByTestId("machine-label")).toHaveLength(1));
});
