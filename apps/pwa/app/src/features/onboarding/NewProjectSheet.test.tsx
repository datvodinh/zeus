import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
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

describe("freshFace", () => {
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

  test("standalone with a way out, Skip leaves without a project", async () => {
    const onLater = vi.fn();
    show({ standalone: true, onLater, app: false });
    await userEvent.click(screen.getByTestId("skip"));
    expect(onLater).toHaveBeenCalledTimes(1);
  });
});

test("on the desk it is a dialog: no round close, and Cancel beside Create closes it", async () => {
  const client = new FakeClient()
    .on("repoList", () => ({ case: "repos", value: { items: [] } }))
    .on("repositoryList", () => ({
      case: "repositories",
      value: { app: true, repositories: [], owners: [] },
    }));
  client.fleet = fleetView({ machines: [machineVm()] });
  const onClose = vi.fn();
  renderScreen(<NewProjectSheet onCreated={() => {}} onClose={onClose} />, { client, wide: true });
  expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
  const cancel = screen.getByRole("button", { name: "Cancel" });
  expect(cancel.nextElementSibling).toBe(screen.getByTestId("sheet-primary"));
  await userEvent.click(cancel);
  expect(onClose).toHaveBeenCalledTimes(1);
});
