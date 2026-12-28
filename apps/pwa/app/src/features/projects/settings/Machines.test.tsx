import { phrase } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { useToast } from "../../../lib/toast.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { project, renderScreen } from "../../../test/render.tsx";
import { fleetView, machineVm } from "../../../test/vm.ts";
import { Integration } from "./Integration.tsx";
import { Machines } from "./Machines.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  phrase: { ok: vi.fn(), suggest: vi.fn(), opens: vi.fn(), restoreKey: vi.fn() },
}));

const words = "legal winner thank year wave sausage worth useful legal winner thank yellow";
const sealed = new Uint8Array([1, 2, 3]);

beforeEach(() => {
  history.replaceState(null, "", "/");
  vi.mocked(phrase.ok).mockReset().mockReturnValue(true);
  vi.mocked(phrase.suggest).mockReset().mockReturnValue([]);
  vi.mocked(phrase.opens).mockReset().mockReturnValue(true);
  vi.mocked(phrase.restoreKey)
    .mockReset()
    .mockReturnValue(new Uint8Array([9, 9]));
});

const Said = () => <output data-testid="said">{useToast()?.text}</output>;

interface World {
  p?: Parameters<typeof project>[0];
  machines?: ReturnType<typeof machineVm>[];
  client?: FakeClient;
  backups?: object;
}
const studio = machineVm({ id: "m1", name: "Studio" });
const mini = machineVm({ id: "m2", name: "Mini", os: "linux", arch: "amd64" });
const attic = machineVm({ id: "m3", name: "Attic", online: false });
const off = { ...studio, online: false };
const old = machineVm({ id: "gone", name: "Old", online: false, status: "revoked" });

function show(w: World = {}) {
  const client = (w.client ?? new FakeClient()).on("backupList", () => ({
    case: "backups",
    value: w.backups ?? {},
  }));
  client.fleet = fleetView({ machines: w.machines ?? [studio, mini, attic] });
  const reloadProjects = vi.fn();
  const p = project({ coordinatorMachine: "m1", instructions: "be kind", avatar: "cap.mint", ...w.p });
  renderScreen(
    <>
      <Machines p={p} />
      {p.repository && <Integration project="p1" repository={p.repository} />}
      <Said />
    </>,
    { client, projects: [p], reloadProjects },
  );
  return { client, reloadProjects };
}

const access = (name: string) => screen.getByRole<HTMLSelectElement>("combobox", { name: `${name} access` });
const offers = (name: string) => [...access(name).options].map((o) => [o.text, o.disabled]);

test.each([
  ["a machine that is on", {}, undefined],
  ["a machine that is off", { machines: [off, mini] }, "Offline"],
  ["a project on its standby", { p: { standbyFor: "m2" } }, "Until Mini is back"],
  [
    "a project being restored",
    { p: { coordinatorState: "restoring", restoringOn: "m2" } },
    "Restoring on Mini",
  ],
  ["a project on its way", { p: { coordinatorState: "moving" } }, "Moving to Studio"],
  ["a project with no machine", { p: { coordinatorMachine: "" } }, "No machine yet"],
  ["a removed machine", { p: { coordinatorMachine: "gone", lostWith: "Old" } }, "Removed"],
] as [string, World, string | undefined][])("%s reads its state", (_, world, want) => {
  show(world);
  expect(screen.queryByTestId("coordinator-state")?.textContent).toBe(want);
});

test("a project lost with its machine is offered no other one here", () => {
  show({
    p: { coordinatorMachine: "gone", lostWith: "Old" },
    machines: [old, mini],
    backups: { publicKey: "k", backups: [] },
  });
  expect(screen.getByTestId("coordinator-now").textContent).toContain("Old");
  expect(offers("Mini")).toEqual([
    ["Allowed", false],
    ["Ask me first", false],
  ]);
  expect(screen.queryByTestId("coordinator-standby")).toBeNull();
});

test("another machine takes the project with all it has; one that is off can't", async () => {
  const { client, reloadProjects } = show();
  expect(screen.getByTestId("coordinator-now").textContent).toBe("StudioRuns this project");
  expect([offers("Mini")[0], offers("Attic")[0]]).toEqual([
    ["Runs this project", false],
    ["Runs this project", true],
  ]);
  await userEvent.selectOptions(access("Mini"), "runs");
  await waitFor(() => expect(reloadProjects).toHaveBeenCalledOnce());
  expect(client.sentOf("projectUpdate")).toEqual([
    expect.objectContaining({ instructions: "be kind", avatar: "cap.mint", coordinatorMachine: "m2" }),
  ]);
});

test("a refused move says why and can be tried again", async () => {
  const client = new FakeClient().fail("projectUpdate", "unavailable", "Mini did not answer");
  const { reloadProjects } = show({ client });
  await userEvent.selectOptions(access("Mini"), "runs");
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Mini did not answer"));
  expect(reloadProjects).not.toHaveBeenCalled();
  expect(offers("Mini")[0]).toEqual(["Runs this project", false]);
});

test.each([
  ["while it is on its way", { p: { coordinatorState: "moving" } }],
  ["from a machine that is off, without a backup", { machines: [off, mini] }],
] as [string, World][])("nothing can be moved %s", (_, world) => {
  show(world);
  expect(offers("Mini")[0]).toEqual(["Runs this project", true]);
});

test("a machine is allowed, asked for, or only this thread's, whose choice is said and can't be picked", async () => {
  const { client } = show({ p: { machines: ["m2"], machinesOnce: ["m3"] } });
  expect([access("Mini").value, access("Attic").value]).toEqual(["always", "once"]);
  expect(offers("Attic")[2]).toEqual(["This thread", true]);
  await userEvent.selectOptions(access("Attic"), "always");
  await userEvent.selectOptions(access("Mini"), "ask");
  expect(client.sentOf("projectUpdate").map((u) => [u.allowMachines, u.revokeMachines])).toEqual([
    [["m3"], []],
    [[], ["m2"]],
  ]);
});

test("another machine takes over when it is off, or the project waits", async () => {
  const { client } = show({ p: { coordinatorStandby: "m2" } });
  const standby = screen.getByRole<HTMLSelectElement>("combobox", { name: "If Studio is off" });
  expect([...standby.options].map((o) => o.text)).toEqual(["It waits", "Use Mini", "Use Attic"]);
  await userEvent.selectOptions(standby, "");
  await userEvent.selectOptions(standby, "m3");
  await waitFor(() => expect(client.sentOf("projectUpdate")).toHaveLength(2));
  expect(client.sentOf("projectUpdate").map((u) => u.coordinatorStandby)).toEqual(["none", "m3"]);
});

test("what waits to be pushed is a row only while there is something to say", () => {
  show({ p: { stateUnpushed: 4 } });
  expect(screen.getByTestId("state-unpushed").textContent).toBe("Not pushed yet4 changes");
});

const branch = (over = {}) => ({
  case: "integration" as const,
  value: { project: "p1", repository: "acme/site", branch: "next", base: "main", ahead: 2, ...over },
});

test("work that is ahead can be proposed, and the pull request it makes opens", async () => {
  const client = new FakeClient()
    .on("integrationGet", () => branch())
    .fail("integrationPropose", "failed_precondition", "The App cannot open pull requests");
  show({ p: { repository: "acme/site" }, client });
  expect((await screen.findByTestId("integration-ahead")).textContent).toBe("2 commits not in main yet");
  await userEvent.click(screen.getByTestId("integration-propose"));
  await waitFor(() =>
    expect(screen.getByTestId("said").textContent).toBe("The App cannot open pull requests"),
  );
  client.on("integrationPropose", () => branch({ pullRequest: { number: 12 } }));
  await waitFor(() =>
    expect(screen.getByTestId<HTMLButtonElement>("integration-propose").disabled).toBe(false),
  );
  await userEvent.click(screen.getByTestId("integration-propose"));
  await waitFor(() => expect(location.pathname).toBe("/p/p1/pr/acme/site/12"));
});

test("a pull request that is open already is a row that goes to it", async () => {
  const client = new FakeClient().on("integrationGet", () => branch({ pullRequest: { number: 12 } }));
  show({ p: { repository: "acme/site" }, client });
  await userEvent.click(await screen.findByTestId("integration-pull"));
  expect(screen.queryByTestId("integration-propose")).toBeNull();
  expect(location.pathname).toBe("/p/p1/pr/acme/site/12");
});

test("restoring opens the backup's key here, and only the key sealed for the new machine is sent", async () => {
  const client = new FakeClient().on("backupBox", () => ({
    case: "boxKey",
    value: { machine: "m2", key: new Uint8Array([7]) },
  }));
  const { reloadProjects } = show({
    client,
    machines: [off, mini],
    backups: { publicKey: "pk", backups: [{ project: "p1", atMs: 1000n, sealedKey: sealed }] },
  });
  await waitFor(() => expect(offers("Mini")[0]).toEqual(["Restore this project here", false]));
  await userEvent.selectOptions(access("Mini"), "runs");
  await userEvent.click(screen.getByTestId("restore-words"));
  await userEvent.paste(words);
  await userEvent.click(screen.getByTestId("restore-go"));
  await waitFor(() => expect(reloadProjects).toHaveBeenCalled());
  expect(phrase.restoreKey).toHaveBeenCalledWith(words, "p1", "m2", sealed, new Uint8Array([7]));
  expect(client.sentOf("backupRestore")).toEqual([
    { project: "p1", machine: "m2", key: new Uint8Array([9, 9]) },
  ]);
  expect(JSON.stringify(client.sent)).not.toContain("legal");
  await waitFor(() => expect(screen.queryByTestId("restore-sheet")).toBeNull());
});
