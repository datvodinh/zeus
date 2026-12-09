import { phrase } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { CoordinatorScreen } from "./CoordinatorScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  phrase: { ok: vi.fn(), suggest: vi.fn(), opens: vi.fn(), restoreKey: vi.fn() },
}));

const words = "legal winner thank year wave sausage worth useful legal winner thank yellow";
const sealed = new Uint8Array([1, 2, 3]);

beforeEach(() => {
  vi.mocked(phrase.ok).mockReset().mockReturnValue(true);
  vi.mocked(phrase.suggest).mockReset().mockReturnValue([]);
  vi.mocked(phrase.opens).mockReset().mockReturnValue(true);
  vi.mocked(phrase.restoreKey)
    .mockReset()
    .mockReturnValue(new Uint8Array([9, 9]));
});

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

type P = Parameters<typeof project>[0];
interface World {
  p?: P;
  machines?: ReturnType<typeof machineVm>[];
  client?: FakeClient;
  backups?: { publicKey?: string; backups?: { project: string; atMs?: bigint; sealedKey?: Uint8Array }[] };
}
const studio = machineVm({ id: "m1", name: "Studio" });
const mini = machineVm({ id: "m2", name: "Mini", os: "linux", arch: "amd64" });
const attic = machineVm({ id: "m3", name: "Attic", online: false });

function show(w: World = {}) {
  const client = (w.client ?? new FakeClient()).on("backupList", () => ({
    case: "backups",
    value: w.backups ?? {},
  }));
  client.fleet = fleetView({ machines: w.machines ?? [studio, mini, attic] });
  const reloadProjects = vi.fn();
  const p = project({
    id: "p1",
    name: "Site",
    coordinatorMachine: "m1",
    env: "dev",
    instructions: "be kind",
    ...w.p,
  });
  renderScreen(
    <>
      <CoordinatorScreen project="p1" />
      <Toasts />
    </>,
    { client, projects: [p], reloadProjects },
  );
  return { client, reloadProjects };
}
const state = () => screen.getByTestId("coordinator-state").textContent;
const rows = () => within(screen.getByTestId("coordinator-move")).getAllByRole<HTMLButtonElement>("button");

describe("where the coordinator runs", () => {
  test("names the computer and says it is online", () => {
    show();
    expect(screen.getByTestId("coordinator-now").textContent).toContain("Studio");
    expect(state()).toBe("Online");
  });

  test.each([
    ["an offline computer", { machines: [{ ...studio, online: false }, mini] }, "Offline"],
    ["a project on its standby", { p: { standbyFor: "m2" } }, "Until Mini is back"],
    [
      "a project being restored",
      { p: { coordinatorState: "restoring", restoringOn: "m2" } },
      "Restoring on Mini",
    ],
    ["a project with no computer", { p: { coordinatorMachine: "" } }, "No computer yet"],
    ["a computer that is gone from the fleet", { p: { coordinatorMachine: "gone" } }, "No computer yet"],
  ] as [string, World, string][])("%s reads %s", (_, world, want) => {
    show(world);
    expect(state()).toBe(want);
  });
});

describe("moving", () => {
  test("offers every other approved computer that can host; offline ones are named so and off", () => {
    show({
      machines: [
        studio,
        mini,
        attic,
        machineVm({ id: "m4", canHost: false }),
        machineVm({ id: "m5", status: "pending" }),
      ],
    });
    expect(within(screen.getByTestId("coordinator-move")).getByText("Move To")).toBeTruthy();
    expect(rows().map((r) => [r.querySelector("span > span")?.textContent, r.disabled])).toEqual([
      ["Mini", false],
      ["Attic", true],
    ]);
    expect(rows()[0]?.textContent).toContain("Linux · amd64");
    expect(rows()[1]?.textContent).toContain("Offline");
  });

  test("a move sends the whole project with the new computer and reloads the list", async () => {
    const { client, reloadProjects } = show();
    await userEvent.click(rows()[0] as HTMLElement);
    await waitFor(() => expect(reloadProjects).toHaveBeenCalledTimes(1));
    expect(client.sentOf("projectUpdate")).toEqual([
      {
        id: "p1",
        name: "Site",
        instructions: "be kind",
        repos: [],
        machines: [],
        env: "dev",
        sessionVisibility: "",
        icon: "",
        color: "",
        avatar: "",
        coordinatorMachine: "m2",
      },
    ]);
  });

  test("a refused move is said in a toast and the list is not reloaded", async () => {
    const { reloadProjects } = show({
      client: new FakeClient().fail("projectUpdate", "unavailable", "Mini did not answer"),
    });
    await userEvent.click(rows()[0] as HTMLElement);
    await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Mini did not answer"));
    expect(reloadProjects).not.toHaveBeenCalled();
    expect(rows()[0]?.disabled).toBe(false);
  });

  test("from a computer that is off and with no backup, nothing can be moved", () => {
    show({ machines: [{ ...studio, online: false }, mini] });
    expect(rows()[0]?.disabled).toBe(true);
  });

  test("with a single computer there is nowhere to move and no standby to choose", () => {
    show({ machines: [studio] });
    expect(screen.queryByTestId("coordinator-move")).toBeNull();
    expect(screen.queryByTestId("coordinator-standby-row")).toBeNull();
  });
});

describe("environment and standby", () => {
  test("choosing an environment saves it and reloads", async () => {
    const { client, reloadProjects } = show();
    const env = screen.getByTestId<HTMLSelectElement>("project-env");
    expect(env.value).toBe("dev");
    await userEvent.selectOptions(env, "prod");
    await waitFor(() => expect(reloadProjects).toHaveBeenCalled());
    expect(client.sentOf("projectUpdate")[0]).toMatchObject({ id: "p1", env: "prod" });
  });

  test("a project without an environment shows Dev", () => {
    show({ p: { env: "" } });
    expect(screen.getByTestId<HTMLSelectElement>("project-env").value).toBe("dev");
  });

  test("a refused environment change is said in a toast", async () => {
    show({ client: new FakeClient().fail("projectUpdate", "denied", "Confirm with your passkey") });
    await userEvent.selectOptions(screen.getByTestId("project-env"), "prod");
    await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Confirm with your passkey"));
  });

  test("a standby is one of the other computers; Off sends none", async () => {
    const { client } = show({ p: { coordinatorStandby: "m2" } });
    const standby = screen.getByTestId<HTMLSelectElement>("coordinator-standby");
    expect([...standby.options].map((o) => o.text)).toEqual(["Off", "Mini", "Attic"]);
    expect(standby.value).toBe("m2");
    await userEvent.selectOptions(standby, "");
    await userEvent.selectOptions(standby, "m3");
    await waitFor(() => expect(client.sentOf("projectUpdate")).toHaveLength(2));
    expect(
      client.sentOf("projectUpdate").map((u: { coordinatorStandby: string }) => u.coordinatorStandby),
    ).toEqual(["none", "m3"]);
  });

  test("while the project runs on its standby, no standby can be chosen", () => {
    show({ p: { standbyFor: "m2" } });
    expect(screen.queryByTestId("coordinator-standby-row")).toBeNull();
  });
});

describe("what is saved", () => {
  test.each([
    [1, "1 change"],
    [4, "4 changes"],
  ])("%i unpushed state change reads %s", (n, want) => {
    show({ p: { stateUnpushed: n } });
    expect(screen.getByTestId("state-unpushed").textContent).toContain(want);
  });

  test("nothing unpushed and backups off show neither row", async () => {
    const { client } = show();
    await waitFor(() => expect(client.sentOf("backupList")).toHaveLength(1));
    expect(screen.queryByTestId("state-unpushed")).toBeNull();
    expect(screen.queryByTestId("coordinator-backup")).toBeNull();
  });

  test("with backups on, a project not backed up yet is waiting", async () => {
    show({ backups: { publicKey: "pk", backups: [{ project: "p1" }] } });
    expect((await screen.findByTestId("coordinator-backup")).textContent).toContain("Waiting");
  });
});

const integration = (over = {}) => ({
  case: "integration" as const,
  value: { project: "p1", repository: "acme/site", branch: "integration", base: "main", ahead: 0, ...over },
});

describe("integration branch", () => {
  test("a project without a repository has no integration group and asks for none", () => {
    const { client } = show();
    expect(screen.queryByTestId("integration")).toBeNull();
    expect(client.sentOf("integrationGet")).toEqual([]);
  });

  test("up to date: the branch and repository, and nothing to propose", async () => {
    show({
      p: { repository: "acme/site" },
      client: new FakeClient().on("integrationGet", () => integration()),
    });
    expect((await screen.findByTestId("integration-branch")).textContent).toBe("integrationacme/site");
    expect(screen.getByTestId("integration-ahead").textContent).toBe("Ahead of mainUp to date");
    expect(screen.queryByTestId("integration-propose")).toBeNull();
    expect(screen.queryByTestId("integration-pull")).toBeNull();
  });

  test.each([
    [1, "1 commit"],
    [3, "3 commits"],
  ])("%i ahead reads %s and can be proposed", async (ahead, want) => {
    show({
      p: { repository: "acme/site" },
      client: new FakeClient().on("integrationGet", () => integration({ ahead })),
    });
    expect((await screen.findByTestId("integration-ahead")).textContent).toContain(want);
    expect(screen.getByTestId("integration-propose").textContent).toBe("Propose merge into main");
  });

  test("proposing opens the pull request it made", async () => {
    const client = new FakeClient()
      .on("integrationGet", () => integration({ ahead: 2 }))
      .on("integrationPropose", () => integration({ ahead: 2, pullRequest: { number: 12 } }));
    show({ p: { repository: "acme/site" }, client });
    await userEvent.click(await screen.findByTestId("integration-propose"));
    await waitFor(() => expect(location.pathname).toBe("/p/p1/pr/acme/site/12"));
    expect(client.sentOf("integrationPropose")).toEqual([{ project: "p1" }]);
    await waitFor(() => expect(client.sentOf("integrationGet")).toHaveLength(2));
  });

  test("a refused proposal is said in a toast and can be tried again", async () => {
    const client = new FakeClient()
      .on("integrationGet", () => integration({ ahead: 2 }))
      .fail("integrationPropose", "failed_precondition", "The App cannot open pull requests");
    show({ p: { repository: "acme/site" }, client });
    await userEvent.click(await screen.findByTestId("integration-propose"));
    await waitFor(() =>
      expect(screen.getByTestId("toast").textContent).toBe("The App cannot open pull requests"),
    );
    expect(location.pathname).toBe("/");
    expect(screen.getByTestId("integration-propose").textContent).toBe("Propose merge into main");
  });

  test("an open pull request is a row that goes to it instead of proposing another", async () => {
    const client = new FakeClient().on("integrationGet", () =>
      integration({ ahead: 2, pullRequest: { number: 12 } }),
    );
    show({ p: { repository: "acme/site" }, client });
    const row = await screen.findByTestId("integration-pull");
    expect(row.textContent).toBe("Merge into main#12");
    expect(screen.queryByTestId("integration-propose")).toBeNull();
    await userEvent.click(row);
    expect(location.pathname).toBe("/p/p1/pr/acme/site/12");
  });
});

describe("restoring from the backup", () => {
  const gone: World = {
    machines: [{ ...studio, online: false }, mini],
    backups: { publicKey: "pk", backups: [{ project: "p1", atMs: 1000n, sealedKey: sealed }] },
  };

  test("when its computer is off and a backup exists, the others restore instead of taking a move", async () => {
    show(gone);
    expect(await within(screen.getByTestId("coordinator-move")).findByText("Restore To")).toBeTruthy();
    expect(rows()[0]?.disabled).toBe(false);
  });

  test("the phrase opens the backup's key here, seals it for the chosen computer, and only that is sent", async () => {
    const client = new FakeClient().on("backupBox", () => ({
      case: "boxKey",
      value: { machine: "m2", key: new Uint8Array([7]) },
    }));
    const { reloadProjects } = show({ ...gone, client });
    await within(screen.getByTestId("coordinator-move")).findByText("Restore To");
    await userEvent.click(rows()[0] as HTMLElement);
    await userEvent.click(screen.getByTestId("restore-words"));
    await userEvent.paste(words);
    await userEvent.click(screen.getByTestId("restore-go"));
    await waitFor(() => expect(reloadProjects).toHaveBeenCalled());
    expect(phrase.opens).toHaveBeenCalledWith(words, "p1", sealed);
    expect(phrase.restoreKey).toHaveBeenCalledWith(words, "p1", "m2", sealed, new Uint8Array([7]));
    expect(client.sentOf("backupBox")).toEqual([{ machine: "m2" }]);
    expect(client.sentOf("backupRestore")).toEqual([
      { project: "p1", machine: "m2", key: new Uint8Array([9, 9]) },
    ]);
    expect(JSON.stringify(client.sent)).not.toContain("legal");
    await waitFor(() => expect(screen.queryByTestId("restore-sheet")).toBeNull());
    expect(client.sentOf("backupList")).toHaveLength(2);
  });

  test("words that do not open the backup say so and nothing is sent", async () => {
    vi.mocked(phrase.opens).mockReturnValue(false);
    const { client } = show(gone);
    await within(screen.getByTestId("coordinator-move")).findByText("Restore To");
    await userEvent.click(rows()[0] as HTMLElement);
    await userEvent.click(screen.getByTestId("restore-words"));
    await userEvent.paste(words);
    await userEvent.click(screen.getByTestId("restore-go"));
    expect(screen.getByTestId("restore-wrong").textContent).toBe("These words don’t open the backup");
    expect(client.sentOf("backupBox")).toEqual([]);
    expect(client.sentOf("backupRestore")).toEqual([]);
  });

  test("a restore the broker refuses is said in the sheet, which stays open", async () => {
    const client = new FakeClient().fail("backupBox", "unavailable", "Mini is not connected");
    show({ ...gone, client });
    await within(screen.getByTestId("coordinator-move")).findByText("Restore To");
    await userEvent.click(rows()[0] as HTMLElement);
    await userEvent.click(screen.getByTestId("restore-words"));
    await userEvent.paste(words);
    await userEvent.click(screen.getByTestId("restore-go"));
    await waitFor(() =>
      expect(screen.getByTestId("restore-wrong").textContent).toBe("Mini is not connected"),
    );
    expect(screen.getByTestId("restore-sheet")).toBeTruthy();
  });

  test("a project already running on its standby is moved, not restored", async () => {
    show({ ...gone, p: { standbyFor: "m2" } });
    await screen.findByTestId("coordinator-backup");
    expect(within(screen.getByTestId("coordinator-move")).getByText("Move To")).toBeTruthy();
  });
});
