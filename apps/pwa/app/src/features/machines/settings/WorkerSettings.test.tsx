import { type Machine, MachineSettingsStateSchema } from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { useMachines } from "../../../hooks/machines/useMachines.ts";
import { toast } from "../../../lib/toast.ts";
import { machine } from "../../../test/controlKit.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { renderScreen } from "../../../test/render.tsx";
import { WorkerSettings } from "./WorkerSettings.tsx";

vi.mock("../../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => vi.mocked(toast).mockClear());

type S = MessageInitShape<typeof MachineSettingsStateSchema>;
type M = { os?: string; role?: string; version?: string; online?: boolean };

const off = { editor: "off", idleMinutes: 10 };
const more = { ...off, desktops: false, checkouts: { checkouts: [] } };
const usual: S = { applied: off, editors: ["code-server"], editorAddress: true };

function Box() {
  const { machines, reload } = useMachines();
  return machines.map((m: Machine) => <WorkerSettings key={m.id} m={m} reload={reload} />);
}

async function show(settings: S | undefined, over: M = {}, client = new FakeClient()) {
  const row = (s: S | undefined) =>
    machine({
      name: "box",
      os: "linux",
      ...over,
      ...(s && { settings: create(MachineSettingsStateSchema, s) }),
    });
  let current = row(settings);
  client.on("machineList", () => ({ case: "machines", value: { machines: [current] } }));
  renderScreen(<Box />, { client });
  await waitFor(() => expect(client.sentOf("machineList")).not.toEqual([]));
  return {
    client,
    user: userEvent.setup(),
    become: (next: S) => {
      current = row(next);
      act(() => client.emit("fleet"));
    },
  };
}

const words = (row: Element) => {
  const said = Array.from(row.querySelectorAll(".one"), (e) => e.textContent)
    .filter(Boolean)
    .join(" | ");
  return row.querySelector("select") ? `${said} ⌄` : said;
};

const rows = async () => {
  const settings = await screen.findByTestId("machine-settings");
  const checkouts = screen.queryByTestId("machine-checkouts");
  return [settings, checkouts].flatMap((group) =>
    Array.from(group?.querySelectorAll(".rows > *") ?? [], words),
  );
};

const idle = "Close idle sessions | After 10 min ⌄";

test.each<[string, S | undefined, M, string[]]>([
  ["nothing chosen", usual, {}, ["Editor | Off ⌄", idle]],
  ["too old for settings", undefined, { version: "1.24.9" }, ["After its next update | 1.24.9"]],
  [
    "no address on the server",
    { ...usual, editorAddress: false },
    {},
    ["Editor | Not set up on the server", idle],
  ],
  ["no editor there", { ...usual, editors: [] }, {}, ["Editor | Not installed", idle]],
  ["one it installs itself", { ...usual, editors: [], installs: ["vscode"] }, {}, ["Editor | Off ⌄", idle]],
  [
    "an install that failed",
    {
      ...usual,
      editors: [],
      installs: ["vscode"],
      chosen: { editor: "vscode" },
      errors: { editor: "VS Code could not be installed: no network" },
    },
    {},
    ["Editor | VS Code could not be installed: no network | VS Code ⌄", idle],
  ],
  ["Windows with VS Code", { ...usual, editors: ["vscode"] }, { os: "windows" }, ["Editor | Off ⌄", idle]],
  ["Windows without", { ...usual, editors: [] }, { os: "windows" }, ["Editor | Not installed", idle]],
  [
    "flags hold both, one time off the list",
    {
      ...usual,
      applied: { editor: "vscode", idleMinutes: 3 },
      local: ["editor", "idle"],
      editorAddress: false,
    },
    {},
    [
      "Editor | Set on the machine itself | VS Code",
      "Close idle sessions | Set on the machine itself | After 3 min",
    ],
  ],
  [
    "locked",
    { ...usual, locked: true },
    {},
    ["Editor | Off", "Close idle sessions | After 10 min", "Locked on the machine itself"],
  ],
  ["on its way", { ...usual, chosen: { editor: "code-server" } }, {}, ["Editor | code-server ⌄", idle]],
  [
    "changed while it is away",
    { ...usual, chosen: { editor: "code-server", idleMinutes: 60 } },
    { online: false },
    [
      "Editor | When it is back online | code-server ⌄",
      "Close idle sessions | When it is back online | After 1 hour ⌄",
    ],
  ],
  [
    "the chosen one is gone",
    { ...usual, editors: [], chosen: { editor: "vscode" }, errors: { editor: "vscode was not found" } },
    {},
    ["Editor | vscode was not found | VS Code ⌄", idle],
  ],
  [
    "desktops are not installed, no checkout",
    { ...usual, applied: more },
    {},
    ["Editor | Off ⌄", "Agent desktops | Not installed", idle, "Add a Checkout"],
  ],
  [
    "desktops gone after they were chosen, checkouts in every state",
    {
      ...usual,
      applied: { ...more, checkouts: { checkouts: [{ repo: "acme/web", path: "/srv/web" }] } },
      chosen: {
        desktops: true,
        checkouts: { checkouts: [{ path: "/srv/web" }, { path: "/srv" }, { path: "/new" }] },
      },
      errors: { desktops: "Docker is not running", "checkouts:/srv": "no git repository there" },
    },
    {},
    [
      "Editor | Off ⌄",
      "Agent desktops | Docker is not running",
      idle,
      "acme/web | /srv/web",
      "/srv | no git repository there",
      "/new",
      "Add a Checkout",
    ],
  ],
  [
    "flags hold desktops and checkouts",
    {
      ...usual,
      local: ["desktops", "checkouts"],
      applied: { ...more, desktops: true, checkouts: { checkouts: [{ repo: "web", path: "/srv/web" }] } },
    },
    {},
    ["Editor | Off ⌄", "Agent desktops | Set on the machine itself | On", idle, "web | /srv/web"],
  ],
])("%s", async (_, settings, over, want) => {
  await show(settings, over);
  expect(await rows()).toEqual(want);
});

test("a capability node has no settings", async () => {
  await show(undefined, { role: "capability" });
  expect(screen.queryByTestId("machine-settings")).toBeNull();
});

test("an editor turned on asks first, says what it accepts, and says when it is on its way", async () => {
  const { client, user, become } = await show({ ...usual, editors: ["code-server", "vscode"] });
  await user.selectOptions(await screen.findByTestId("setting-editor-pick"), "vscode");
  const asks = screen.getByRole("dialog", { name: "box" }).textContent;
  expect(asks).toContain("Turn on the editor?");
  expect(asks).toContain("Microsoft’s license");
  expect(client.sentOf("machineDecide")).toEqual([]);
  await user.click(screen.getByTestId("editor-on-continue"));
  await waitFor(() => expect(screen.queryByTestId("editor-on-sheet")).toBeNull());
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", settings: { editor: "vscode" } },
  ]);
  become({ ...usual, editors: ["code-server", "vscode"], chosen: { editor: "vscode" } });
  const pick = await screen.findByRole("combobox", { name: "Editor, on its way" });
  expect(pick).toHaveProperty("value", "vscode");
  become({
    ...usual,
    chosen: { editor: "vscode" },
    applied: { editor: "vscode", idleMinutes: 10 },
    editors: ["vscode"],
  });
  await waitFor(() =>
    expect(screen.getByRole("combobox", { name: "Editor" })).toHaveProperty("value", "vscode"),
  );
});

test("an editor the machine installs itself says so, asks once, and is on its way", async () => {
  const { client, user, become } = await show({ ...usual, installs: ["vscode"] });
  const pick = await screen.findByTestId("setting-editor-pick");
  expect(Array.from(pick.querySelectorAll("option"), (o) => o.textContent)).toEqual([
    "Off",
    "code-server",
    "Install VS Code",
  ]);
  await user.selectOptions(pick, "vscode");
  const asks = screen.getByRole("dialog", { name: "box" }).textContent;
  expect(asks).toContain("Install VS Code and turn it on?");
  expect(asks).toContain("Microsoft’s license");
  await user.click(screen.getByTestId("editor-on-continue"));
  expect(client.sentOf("machineDecide").map((d) => d.settings)).toEqual([{ editor: "vscode" }]);
  become({ ...usual, installs: ["vscode"], chosen: { editor: "vscode" } });
  expect(await screen.findByRole("combobox", { name: "Editor, on its way" })).toHaveProperty(
    "value",
    "vscode",
  );
});

test("closing the question leaves the row as it was", async () => {
  const { client, user } = await show(usual);
  await user.selectOptions(await screen.findByTestId("setting-editor-pick"), "code-server");
  expect(screen.getByRole("dialog").textContent).not.toContain("Microsoft");
  await user.click(screen.getByTestId("sheet-close"));
  expect(screen.getByTestId("setting-editor-pick")).toHaveProperty("value", "off");
  expect(client.sentOf("machineDecide")).toEqual([]);
});

test("off and the idle time are sent at once, and a refusal is told in a toast", async () => {
  const { client, user } = await show(
    { ...usual, applied: { editor: "code-server", idleMinutes: 10 } },
    {},
    new FakeClient().fail("machineDecide", "conflict", "settings are locked on box"),
  );
  await user.selectOptions(await screen.findByTestId("setting-editor-pick"), "off");
  await waitFor(() => expect(toast).toHaveBeenCalledWith("settings are locked on box"));
  await user.selectOptions(screen.getByTestId("setting-idle-pick"), "30");
  expect(client.sentOf("machineDecide").map((d) => d.settings)).toEqual([
    { editor: "off" },
    { idleMinutes: 30 },
  ]);
});

test("Not installed and Not set up open what to do", async () => {
  const { user, become } = await show({ ...usual, editors: [] });
  await user.click(await screen.findByTestId("setting-editor"));
  const install = screen.getByTestId("editor-install");
  expect(install.textContent).toContain("Run this on box");
  expect(install.textContent).toContain("code-server.dev");
  await user.click(within(install).getByTestId("sheet-close"));
  become({ ...usual, editorAddress: false });
  await waitFor(() => expect(screen.getByTestId("setting-editor").textContent).toContain("Not set up"));
  await user.click(screen.getByTestId("setting-editor"));
  expect(screen.getByTestId("editor-server").textContent).toContain(
    `EDITOR_HOST=editor.${location.hostname}`,
  );
});

test("desktops turn on and off at once", async () => {
  const { client, user, become } = await show({
    ...usual,
    desktopsFound: true,
    applied: { ...more, desktops: true },
  });
  const toggle = await screen.findByRole("switch", { name: "Agent desktops" });
  expect(toggle.getAttribute("aria-checked")).toBe("true");
  await user.click(toggle);
  expect(client.sentOf("machineDecide").map((d) => d.settings)).toEqual([{ desktops: false }]);
  become({ ...usual, desktopsFound: true, chosen: { desktops: false }, applied: more });
  await waitFor(() =>
    expect(screen.getByRole("switch", { name: "Agent desktops" }).getAttribute("aria-checked")).toBe("false"),
  );
});

test("a checkout is added beside the others with your passkey, and removed at once", async () => {
  const one: S = {
    ...usual,
    chosen: { checkouts: { checkouts: [{ path: "/srv/web" }] } },
    applied: { ...more, checkouts: { checkouts: [{ repo: "acme/web", path: "/srv/web" }] } },
  };
  const { client, user } = await show(one);
  await user.click(await screen.findByTestId("checkout-add"));
  expect(screen.getByTestId("checkout-continue")).toHaveProperty("disabled", true);
  await user.type(screen.getByTestId("checkout-path"), " /srv/api/ {Enter}");
  await waitFor(() => expect(screen.queryByTestId("checkout-sheet")).toBeNull());
  await user.click(screen.getByRole("button", { name: "Remove acme/web" }));
  const sent = client.sentOf("machineDecide").map((d) => d.settings.checkouts.checkouts);
  expect(sent).toEqual([[{ path: "/srv/web" }, { path: "/srv/api" }], []]);
});

test("a path the broker refuses stays on the sheet with its words", async () => {
  const { user } = await show(
    { ...usual, applied: more },
    {},
    new FakeClient().fail("machineDecide", "bad_request", "give the whole path"),
  );
  await user.click(await screen.findByTestId("checkout-add"));
  await user.type(screen.getByTestId("checkout-path"), "web");
  await user.click(screen.getByTestId("checkout-continue"));
  await waitFor(() =>
    expect(screen.getByTestId("checkout-sheet").textContent).toContain("give the whole path"),
  );
});

test("a Windows worker without an editor says how to install one there", async () => {
  const { user } = await show({ ...usual, editors: [] }, { os: "windows" });
  await user.click(await screen.findByTestId("setting-editor"));
  expect(screen.getByTestId("editor-install").textContent).toContain(
    "winget install Microsoft.VisualStudioCode",
  );
});
