import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { hostsOf } from "./CoordinatorRow.tsx";
import { NewProjectSheet } from "./NewProjectSheet.tsx";
import { freshFace } from "./ProjectFace.tsx";

interface World {
  machines?: ReturnType<typeof machineVm>[];
  app?: boolean;
  repositories?: { name: string; private?: boolean; takenBy?: string }[];
  owners?: string[];
  checkedOut?: { repo: string; machines: string[] }[];
  client?: FakeClient;
  standalone?: boolean;
  onAddMachine?: () => void;
  onLater?: () => void;
  taken?: string[];
}

function show(w: World = {}) {
  const client = (w.client ?? new FakeClient())
    .on("repoList", () => ({ case: "repos", value: { items: w.checkedOut ?? [] } }))
    .on("repositoryList", () => ({
      case: "repositories",
      value: {
        app: w.app ?? true,
        repositories: w.repositories ?? [
          { name: "acme/pricing-study", private: true },
          { name: "acme/site", takenBy: "p9" },
        ],
        owners: w.owners ?? ["acme"],
      },
    }));
  if (!w.client) client.on("projectCreate", () => ({ case: "project", value: { project: { id: "p7" } } }));
  client.fleet = fleetView({ machines: w.machines ?? [machineVm()] });
  const onCreated = vi.fn();
  const onClose = vi.fn();
  renderScreen(
    <NewProjectSheet
      onCreated={onCreated}
      onClose={onClose}
      onAddMachine={w.onAddMachine}
      onLater={w.onLater}
      standalone={w.standalone}
    />,
    { client, projects: (w.taken ?? []).map((avatar, i) => project({ id: `x${i}`, avatar })) },
  );
  return { client, onCreated, onClose };
}
const create = () => screen.getByTestId<HTMLButtonElement>("sheet-primary");
const nameField = () => screen.getByTestId<HTMLInputElement>("project-name");
const repos = () => screen.findAllByTestId("repo");

describe("hostsOf", () => {
  test("only approved computers that can host count, and the first online one is the default", () => {
    const { hosts, first } = hostsOf([
      machineVm({ id: "a", status: "pending" }),
      machineVm({ id: "b", canHost: false }),
      machineVm({ id: "c", online: false }),
      machineVm({ id: "d" }),
    ]);
    expect(hosts.map((m) => m.id)).toEqual(["c", "d"]);
    expect(first).toBe("d");
  });

  test("with every host offline the first one is the default; with none there is none", () => {
    expect(
      hostsOf([machineVm({ id: "c", online: false }), machineVm({ id: "d", online: false })]).first,
    ).toBe("c");
    expect(hostsOf([])).toEqual({ hosts: [], first: "" });
  });
});

describe("freshFace", () => {
  test("a first project gets the first look in the first fill", () => {
    const first = freshFace([]);
    expect(first.tone).toBe("1");
    expect(freshFace([`${first.look}-1`])).not.toEqual(first);
  });

  test("when every face is taken it starts over rather than failing", () => {
    const all: string[] = [];
    let next = freshFace(all);
    for (let i = 0; i < 100 && !all.includes(`${next.look}-${next.tone}`); i++) {
      all.push(`${next.look}-${next.tone}`);
      next = freshFace(all);
    }
    expect(all.length).toBeGreaterThan(3);
    expect(new Set(all).size).toBe(all.length);
    expect(freshFace(all)).toEqual({ look: all[0]?.split("-")[0], tone: "1" });
  });
});

describe("NewProjectSheet", () => {
  test("choosing a repository fills the name from it, and Create sends the project as chosen", async () => {
    const { client, onCreated } = show();
    expect(create().disabled).toBe(true);
    const [pricing, site] = await repos();
    expect(pricing?.textContent).toContain("pricing-study");
    expect(pricing?.textContent).toContain("Private");
    expect(site?.textContent).toContain("Used by another project");
    expect((site as HTMLButtonElement).disabled).toBe(true);
    await userEvent.click(pricing as HTMLElement);
    expect(nameField().value).toBe("Pricing study");
    expect(pricing?.getAttribute("aria-checked")).toBe("true");
    await userEvent.click(create());
    await waitFor(() => expect(onCreated).toHaveBeenCalledWith("p7"));
    const sent = client.sentOf("projectCreate")[0];
    expect(sent).toMatchObject({
      name: "Pricing study",
      instructions: "",
      repository: "acme/pricing-study",
      makeRepository: false,
      machines: [],
      coordinatorMachine: "m1",
    });
    expect(sent.avatar).toMatch(/^[a-z]+-1$/);
  });

  test("a name you typed is kept when you choose a repository; choosing it again lets it go", async () => {
    show();
    await userEvent.type(nameField(), "Mine");
    const [pricing] = await repos();
    await userEvent.click(pricing as HTMLElement);
    expect(nameField().value).toBe("Mine");
    expect(create().disabled).toBe(false);
    await userEvent.click(pricing as HTMLElement);
    expect(pricing?.getAttribute("aria-checked")).toBe("false");
    expect(create().disabled).toBe(true);
  });

  test("a filled-in name follows the repository, and is cleared when it is let go", async () => {
    show({ repositories: [{ name: "acme/pricing-study" }, { name: "acme/billing_web" }] });
    const [a, b] = await repos();
    await userEvent.click(a as HTMLElement);
    await userEvent.click(b as HTMLElement);
    expect(nameField().value).toBe("Billing web");
    await userEvent.click(b as HTMLElement);
    expect(nameField().value).toBe("");
  });

  test("a new repository is named after the project under the owner, and Create asks the App to make it", async () => {
    const { client } = show({ owners: ["acme", "initech"] });
    const make = await screen.findByTestId("make-repository");
    expect(make.textContent).toContain("Name the project first");
    await userEvent.click(make);
    expect(create().disabled).toBe(true);
    await userEvent.type(nameField(), "Billing Web!");
    expect(make.textContent).toContain("acme/billing-web, made by the GitHub App");
    await userEvent.selectOptions(screen.getByLabelText("Owner"), "initech");
    expect(make.textContent).toContain("initech/billing-web");
    await userEvent.click(create());
    await waitFor(() =>
      expect(client.sentOf("projectCreate")[0]).toMatchObject({
        name: "Billing Web!",
        repository: "initech/billing-web",
        makeRepository: true,
      }),
    );
  });

  test("a name with nothing a repository could be called cannot make one", async () => {
    show();
    await userEvent.click(await screen.findByTestId("make-repository"));
    await userEvent.type(nameField(), "!!!");
    expect(create().disabled).toBe(true);
  });

  test("with no organization the App can make repositories in, making one is not offered", async () => {
    show({ owners: [] });
    await repos();
    expect(screen.queryByTestId("make-repository")).toBeNull();
  });

  test("a broker without a GitHub App says so, with the command that adds it, and nothing can be created", async () => {
    show({ app: false });
    const missing = await screen.findByTestId("no-github-app");
    expect(missing.textContent).toContain("This broker has no GitHub App.");
    expect(screen.getByTestId("github-app-command").textContent).toContain("mise run configure --github-app");
    await userEvent.type(nameField(), "Mine");
    expect(create().disabled).toBe(true);
  });

  test("with no computer, the Coordinator row says a project needs one and offers Pair a Computer", async () => {
    const onAddMachine = vi.fn();
    show({ machines: [], onAddMachine });
    await userEvent.click((await repos())[0] as HTMLElement);
    expect(create().disabled).toBe(true);
    expect(screen.getByTestId("coordinator-missing").textContent).toContain(
      "No computer yet. A project’s coordinator runs on one of yours.",
    );
    await userEvent.click(screen.getByRole("button", { name: "Pair a Computer" }));
    expect(onAddMachine).toHaveBeenCalledTimes(1);
  });

  test("with computers but none that can host, the row says so and Create stays off", async () => {
    show({ machines: [machineVm({ canHost: false }), machineVm({ id: "m2", status: "pending" })] });
    await userEvent.click((await repos())[0] as HTMLElement);
    expect(create().disabled).toBe(true);
    expect(screen.getByTestId("coordinator-missing").textContent).toContain(
      "None of your computers can run a coordinator.",
    );
    expect(screen.getByTestId("coordinator-add").textContent).toBe("Pair a Computer");
  });

  test("one host is simply named; several can be chosen, offline ones marked and not selectable", async () => {
    const { client } = show({
      machines: [
        machineVm({ id: "m1", name: "Studio" }),
        machineVm({ id: "m2", name: "Mini" }),
        machineVm({ id: "m3", name: "Attic", online: false }),
      ],
    });
    const select = screen.getByTestId<HTMLSelectElement>("project-coordinator");
    expect([...select.options].map((o) => [o.label || o.text, o.disabled])).toEqual([
      ["Studio", false],
      ["Mini", false],
      ["Attic · Offline", true],
    ]);
    expect(select.value).toBe("m1");
    await userEvent.selectOptions(select, "m2");
    await userEvent.click((await repos())[0] as HTMLElement);
    await userEvent.click(create());
    await waitFor(() => expect(client.sentOf("projectCreate")[0]?.coordinatorMachine).toBe("m2"));
  });

  test("unless you chose, the coordinator goes to an online computer that has the repository checked out", async () => {
    const { client } = show({
      machines: [machineVm({ id: "m1", name: "Studio" }), machineVm({ id: "m2", name: "Mini" })],
      checkedOut: [{ repo: "acme/pricing-study", machines: ["m2"] }],
    });
    const [pricing] = await repos();
    await waitFor(() => expect(pricing?.textContent).toContain("Private · Mini"));
    await userEvent.click(pricing as HTMLElement);
    expect(screen.getByTestId<HTMLSelectElement>("project-coordinator").value).toBe("m2");
    await userEvent.click(create());
    await waitFor(() => expect(client.sentOf("projectCreate")[0]?.coordinatorMachine).toBe("m2"));
  });

  test("a repository checked out only on computers that are off says offline", async () => {
    show({
      machines: [machineVm({ id: "m1" }), machineVm({ id: "m3", name: "Attic", online: false })],
      checkedOut: [{ repo: "acme/pricing-study", machines: ["m3"] }],
    });
    await waitFor(async () => expect((await repos())[0]?.textContent).toContain("Private · Attic · offline"));
  });

  test("the face you pick is the one sent; a new project starts with one no project wears", async () => {
    const first = freshFace([]);
    const { client } = show({ taken: [`${first.look}-${first.tone}`] });
    const start = screen.getAllByRole("radio", { checked: true })[0];
    expect(start?.getAttribute("data-testid")).not.toBe(`look-${first.look}`);
    await userEvent.click(screen.getByTestId(`look-${first.look}`));
    await userEvent.click(screen.getByTestId("tone-3"));
    await userEvent.click((await repos())[0] as HTMLElement);
    await userEvent.click(create());
    await waitFor(() => expect(client.sentOf("projectCreate")[0]?.avatar).toBe(`${first.look}-3`));
  });

  // The broker passes the computer's refusal on with its code; the message is the computer's own sentence.
  test.each([
    ["repository_taken", "acme/pricing-study belongs to another project"],
    ["repository_exists", "acme/pricing-study exists already: choose it from the list"],
    ["repository_unreachable", "The GitHub App can’t push to acme/pricing-study"],
    ["no_github_app", "This broker has no GitHub App"],
    ["internal", "Couldn’t create the project"],
  ])("a refusal with code %s is said in words, and Create can be tried again", async (code, want) => {
    const { onCreated } = show({
      client: new FakeClient().fail(
        "projectCreate",
        code,
        "the GitHub App cannot push to acme/pricing-study: give it write access on GitHub",
      ),
    });
    await userEvent.click((await repos())[0] as HTMLElement);
    await userEvent.click(create());
    await waitFor(() => expect(screen.getByTestId("create-failed").textContent).toBe(want));
    expect(onCreated).not.toHaveBeenCalled();
    expect(create().disabled).toBe(false);
  });

  test.each([
    ["no_host", "Pair a computer that can run a coordinator first"],
    ["away", "linux-01 is offline: choose another computer or wait for it"],
  ])(
    "the broker refusing a project with no computer (%s) says its words over Create",
    async (reason, words) => {
      const { onCreated } = show({
        client: new FakeClient().fail("projectCreate", "unavailable", words, reason),
      });
      await userEvent.click((await repos())[0] as HTMLElement);
      await userEvent.click(create());
      await waitFor(() => expect(screen.getByTestId("create-failed").textContent).toBe(words));
      expect(onCreated).not.toHaveBeenCalled();
    },
  );

  test("Enter in the name creates only when the form is ready", async () => {
    const { client } = show();
    await userEvent.type(nameField(), "Mine{Enter}");
    expect(client.sentOf("projectCreate")).toEqual([]);
    await userEvent.click((await repos())[0] as HTMLElement);
    await userEvent.type(nameField(), "{Enter}");
    await waitFor(() => expect(client.sentOf("projectCreate")).toHaveLength(1));
  });

  test("the sheet is a dialog that Close, the dim layer and Escape dismiss", async () => {
    const { onClose } = show();
    expect(screen.getByRole("dialog", { name: "New Project" }).getAttribute("aria-modal")).toBe("true");
    await userEvent.click(screen.getByTestId("new-project-close"));
    fireEvent.keyDown(window, { key: "Escape" });
    await userEvent.click(document.querySelector(".mdim") as Element);
    expect(onClose).toHaveBeenCalledTimes(3);
  });

  test("standalone it is a page with a heading, not a dialog", () => {
    show({ standalone: true });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("heading", { name: "New Project" })).toBeTruthy();
    expect(screen.queryByTestId("new-project-close")).toBeNull();
    expect(screen.queryByTestId("skip")).toBeNull();
  });

  test("standalone with a way out, Skip leaves without a project", async () => {
    const onLater = vi.fn();
    show({ standalone: true, onLater, app: false });
    await userEvent.click(screen.getByTestId("skip"));
    expect(onLater).toHaveBeenCalledTimes(1);
  });
});
