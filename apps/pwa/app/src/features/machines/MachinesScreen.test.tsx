import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { takeToastAction } from "../../lib/toast.ts";
import { machine } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen, type Shell } from "../../test/render.tsx";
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
    "Nothing running",
  ]);
  expect(c.screens()).toEqual(["r"]);
  act(() => c.pushFrame({ run: "r", url: "data:image/jpeg;base64,AA", width: 1280, height: 800, frame: 1 }));
  expect(within(tiles()[0] as HTMLElement).getByTestId("live-screen")).toBeTruthy();
  expect(within(tiles()[0] as HTMLElement).getByTestId("glass").dataset.mood).toBe("think");
});

test("a machine's tile opens it, its screen and VS Code, and hides its picture", async () => {
  const info = machine({ editor: true, screen: { snapshots: { state: "on" } } });
  const c = client([machineVm({ hostOn: true })], [info]);
  c.fleet.desktops = [desktopVm({ kind: "host" })];
  renderScreen(<MachinesScreen />, { client: c, wide: true });
  await waitFor(() => expect(c.sentOf("machineList")).not.toEqual([]));
  await act(async () => {});
  fireEvent.contextMenu(tiles()[0] as HTMLElement);
  expect(menu().map((i) => i.textContent)).toEqual([
    "Open",
    "Open Screen",
    "Open VS Code",
    "Hide Its Screen",
  ]);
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

function open(m: MachineVm, over: Shell & { info?: Machine; agents?: object[] } = {}) {
  const { info = machine(), agents = [], ...shell } = over;
  return renderScreen(<MachineScreen id={m.id} />, {
    client: client([m], [info])
      .on("agentList", () => ({ case: "agents", value: { agents } }))
      .on("nodeCalls", () => ({ case: "nodeCalls", value: { calls: [] } })),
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

const agentRows = () =>
  [...screen.getByTestId("machine-agents").querySelectorAll(".rows > *")].map((r) => r.textContent);

describe("its agents", () => {
  const m = machineVm({ harnesses: ["claude-code", "codex"] });
  const info = machine({
    signIns: [
      { harness: "claude-code", state: "yes", kind: "subscription", plan: "max" },
      { harness: "codex", state: "no" },
      { harness: "opencode", state: "yes" },
    ],
  });

  test("each says its plan or asks for its sign-in, and one opens its page", async () => {
    open(m, { info });
    await waitFor(() =>
      expect(agentRows()).toEqual(["Claude CodeMax", "CodexNot signed inSign In", "Add an Agent"]),
    );
    await userEvent.click(screen.getByTestId("signin-codex"));
    expect(screen.getByTestId("sign-in-sheet")).toBeTruthy();
    await userEvent.click(screen.getByTestId("signin-claude-code"));
    expect(location.pathname).toBe("/machines/agents/claude-code");
  });

  test("one it has but may not run is added with one choice", async () => {
    const c = open(m, { info });
    await userEvent.click(await screen.findByTestId("add-agent"));
    await userEvent.click(screen.getByTestId("allow-opencode"));
    expect(c.sentOf("machineDecide")).toEqual([
      { machine: "m1", decision: "update", harnesses: ["claude-code", "codex", "opencode"] },
    ]);
    expect(c.sentOf("agentSet")).toEqual([]);
  });

  test("one kept to other machines is added to this one as well", async () => {
    const c = open(m, { info, agents: [{ id: "a1", harness: "claude-code", machines: ["Mini"] }] });
    await waitFor(() => expect(agentRows()).toEqual(["CodexNot signed inSign In", "Add an Agent"]));
    await userEvent.click(screen.getByTestId("add-agent"));
    await userEvent.click(screen.getByTestId("allow-claude-code"));
    expect(c.sentOf("machineDecide")).toEqual([]);
    expect(c.sentOf("agentSet")[0]?.agent).toMatchObject({ id: "a1", machines: ["Mini", "Studio"] });
  });
});

test("its name and what it does for you are saved when you leave them", async () => {
  const c = open(machineVm(), { info: machine({ description: "Builds" }) });
  const name = screen.getByTestId("machine-name");
  await userEvent.clear(name);
  await userEvent.type(name, "Attic{Enter}");
  const words = screen.getByTestId("machine-description");
  await userEvent.type(words, " the site");
  await userEvent.tab();
  await waitFor(() =>
    expect(c.sentOf("machineDecide")).toEqual([
      { machine: "m1", decision: "update", name: "Attic" },
      { machine: "m1", decision: "update", description: "Builds the site" },
    ]),
  );
});

test.each([
  ["without a sandbox", false, 1],
  ["with one", true, 0],
])("a machine %s offers to run scripts without it %#", (_, sandbox, rows) => {
  open(machineVm({ sandbox }));
  expect(screen.queryAllByRole("switch", { name: "Run scripts without a sandbox" })).toHaveLength(rows);
});

test("VS Code and the code folders are on the desk only", async () => {
  const info = machine({
    settings: { applied: { editor: "off", checkouts: {} }, editors: ["vscode"], editorAddress: true },
  });
  open(machineVm(), { info });
  await screen.findByTestId("machine-agents");
  expect(screen.queryByTestId("machine-settings")).toBeNull();
  cleanup();
  open(machineVm(), { info, wide: true });
  expect(await screen.findByTestId("machine-settings")).toBeTruthy();
});
