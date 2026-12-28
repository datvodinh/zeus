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
type M = { os?: string; version?: string; online?: boolean };

const off = { editor: "off", idleMinutes: 10 };
const more = { ...off, checkouts: { checkouts: [] } };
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

test.each<[string, S | undefined, M, string[]]>([
  ["nothing chosen", usual, {}, ["VS Code | Off ⌄"]],
  ["too old for settings", undefined, { version: "1.24.9" }, ["After its next update | 1.24.9"]],
  [
    "no address on the server",
    { ...usual, editorAddress: false },
    {},
    ["VS Code | Not set up on the server"],
  ],
  ["no editor there", { ...usual, editors: [] }, {}, ["VS Code | Not installed"]],
  ["one it installs itself", { ...usual, editors: [], installs: ["vscode"] }, {}, ["VS Code | Off ⌄"]],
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
    ["VS Code | VS Code could not be installed: no network | VS Code ⌄"],
  ],
  ["Windows with VS Code", { ...usual, editors: ["vscode"] }, { os: "windows" }, ["VS Code | Off ⌄"]],
  ["Windows without", { ...usual, editors: [] }, { os: "windows" }, ["VS Code | Not installed"]],
  [
    "flags hold it",
    {
      ...usual,
      applied: { editor: "vscode", idleMinutes: 10 },
      local: ["editor"],
      editorAddress: false,
    },
    {},
    ["VS Code | Set on the machine itself | VS Code"],
  ],
  ["locked", { ...usual, locked: true }, {}, ["VS Code | Off", "Locked on the machine itself"]],
  ["on its way", { ...usual, chosen: { editor: "code-server" } }, {}, ["VS Code | code-server ⌄"]],
  [
    "changed while it is away",
    { ...usual, chosen: { editor: "code-server" } },
    { online: false },
    ["VS Code | When it is back online | code-server ⌄"],
  ],
  [
    "the chosen one is gone",
    { ...usual, editors: [], chosen: { editor: "vscode" }, errors: { editor: "vscode was not found" } },
    {},
    ["VS Code | vscode was not found | VS Code ⌄"],
  ],
  ["no code folder", { ...usual, applied: more }, {}, ["VS Code | Off ⌄", "Add a Folder"]],
  [
    "code folders in every state",
    {
      ...usual,
      applied: { ...more, checkouts: { checkouts: [{ repo: "acme/web", path: "/srv/web" }] } },
      chosen: {
        checkouts: { checkouts: [{ path: "/srv/web" }, { path: "/srv" }, { path: "/new" }] },
      },
      errors: { "checkouts:/srv": "no git repository there" },
    },
    {},
    ["VS Code | Off ⌄", "acme/web | /srv/web", "/srv | no git repository there", "/new", "Add a Folder"],
  ],
  [
    "flags hold the code folders",
    {
      ...usual,
      local: ["checkouts"],
      applied: { ...more, checkouts: { checkouts: [{ repo: "web", path: "/srv/web" }] } },
    },
    {},
    ["VS Code | Off ⌄", "web | /srv/web"],
  ],
])("%s", async (_, settings, over, want) => {
  await show(settings, over);
  expect(await rows()).toEqual(want);
});

test("an editor turned on asks first, says what it accepts, and says when it is on its way", async () => {
  const { client, user, become } = await show({ ...usual, editors: ["code-server", "vscode"] });
  await user.selectOptions(await screen.findByTestId("setting-editor-pick"), "vscode");
  const asks = screen.getByRole("dialog", { name: "box" }).textContent;
  expect(asks).toContain("Turn on VS Code?");
  expect(asks).toContain("Microsoft’s license");
  expect(client.sentOf("machineDecide")).toEqual([]);
  await user.click(screen.getByTestId("editor-on-continue"));
  await waitFor(() => expect(screen.queryByTestId("editor-on-sheet")).toBeNull());
  expect(client.sentOf("machineDecide")).toEqual([
    { machine: "m1", decision: "update", settings: { editor: "vscode" } },
  ]);
  become({ ...usual, editors: ["code-server", "vscode"], chosen: { editor: "vscode" } });
  const pick = await screen.findByRole("combobox", { name: "VS Code, on its way" });
  expect(pick).toHaveProperty("value", "vscode");
  become({
    ...usual,
    chosen: { editor: "vscode" },
    applied: { editor: "vscode", idleMinutes: 10 },
    editors: ["vscode"],
  });
  await waitFor(() =>
    expect(screen.getByRole("combobox", { name: "VS Code" })).toHaveProperty("value", "vscode"),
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
  expect(await screen.findByRole("combobox", { name: "VS Code, on its way" })).toHaveProperty(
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

test("off is sent at once, and a refusal is told in a toast", async () => {
  const { client, user } = await show(
    { ...usual, applied: { editor: "code-server", idleMinutes: 10 } },
    {},
    new FakeClient().fail("machineDecide", "conflict", "settings are locked on box"),
  );
  await user.selectOptions(await screen.findByTestId("setting-editor-pick"), "off");
  await waitFor(() => expect(toast).toHaveBeenCalledWith("settings are locked on box"));
  expect(client.sentOf("machineDecide").map((d) => d.settings)).toEqual([{ editor: "off" }]);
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

test("a code folder is added beside the others with your passkey, and removed at once", async () => {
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
