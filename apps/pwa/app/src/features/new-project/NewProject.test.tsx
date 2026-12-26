import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { NewProject } from "./NewProject.tsx";

interface World {
  machines?: ReturnType<typeof machineVm>[];
  app?: boolean;
  owners?: string[];
  checkedOut?: { repo: string; machines: string[] }[];
  client?: FakeClient;
  wide?: boolean;
  later?: boolean;
}

function show(w: World = {}) {
  const client = (w.client ?? new FakeClient())
    .on("repoList", () => ({ case: "repos", value: { items: w.checkedOut ?? [] } }))
    .on("repositoryList", () => ({
      case: "repositories",
      value: {
        app: w.app ?? true,
        repositories: [
          { name: "acme/pricing-study", private: true },
          { name: "acme/billing_web", private: true },
          { name: "acme/site", takenBy: "p9" },
        ],
        owners: w.owners ?? ["acme"],
      },
    }));
  if (!w.client) client.on("projectCreate", () => ({ case: "project", value: { project: { id: "p7" } } }));
  client.fleet = fleetView({ machines: w.machines ?? [machineVm()] });
  const on = { onCreated: vi.fn(), onClose: vi.fn(), onAddMachine: vi.fn() };
  renderScreen(<NewProject {...on} later={w.later} />, { client, wide: w.wide, projects: [] });
  return { client, ...on };
}

const start = () => screen.getByTestId<HTMLButtonElement>("sheet-primary");
const name = () => screen.getByTestId<HTMLInputElement>("project-name");
const code = () => screen.getByTestId("project-code").textContent;
const runs = () => screen.getByRole<HTMLSelectElement>("combobox", { name: "Runs on" });

async function pick(repo: string) {
  await waitFor(() => expect(code()).not.toBe("CodeChoose"));
  await userEvent.click(screen.getByTestId("project-code"));
  await userEvent.click(await screen.findByRole("radio", { name: new RegExp(repo) }));
}

test("a name is all it needs: the code is a new private repository named after the project", async () => {
  const { client, onCreated } = show();
  await waitFor(() => expect(code()).toBe("CodeNew repository"));
  await userEvent.type(name(), "Invoice Tool");
  expect(code()).toBe("Codeacme/invoice-tool");
  await userEvent.type(name(), "{Enter}");
  await waitFor(() => expect(onCreated).toHaveBeenCalledWith("p7"));
  expect(client.sentOf("projectCreate")).toEqual([
    expect.objectContaining({
      name: "Invoice Tool",
      repository: "acme/invoice-tool",
      makeRepository: true,
      coordinatorMachine: "m1",
    }),
  ]);
});

test("a repository names the project until you type a name of your own", async () => {
  show();
  await pick("pricing-study");
  expect(name().value).toBe("Pricing study");
  await pick("billing_web");
  expect(name().value).toBe("Billing web");
  await userEvent.clear(name());
  await userEvent.type(name(), "Mine");
  await pick("pricing-study");
  expect(name().value).toBe("Mine");
  expect(code()).toBe("Codeacme/pricing-study");
});

test("a new repository can't take a name that exists: the page says so and doesn't start", async () => {
  const { client } = show();
  await userEvent.type(name(), "Pricing study{Enter}");
  expect((await screen.findByTestId("create-failed")).textContent).toContain(
    "acme/pricing-study already exists",
  );
  expect(start().disabled).toBe(true);
  expect(client.sentOf("projectCreate")).toEqual([]);
});

test("a machine that has the repository runs the project, unless you choose another", async () => {
  const { client } = show({
    machines: [machineVm({ name: "Studio" }), machineVm({ id: "m2", name: "Mini" })],
    checkedOut: [{ repo: "acme/pricing-study", machines: ["m2"] }],
  });
  expect(runs().value).toBe("m1");
  await pick("pricing-study");
  expect(runs().value).toBe("m2");
  await userEvent.selectOptions(runs(), "m1");
  await userEvent.click(start());
  await waitFor(() => expect(client.sentOf("projectCreate")[0]?.coordinatorMachine).toBe("m1"));
});

test.each([
  [[], "Runs onAdd a Machine"],
  [[machineVm({ canHost: false })], "Runs onNone of your machines can run a projectAdd a Machine"],
])("without a machine that can run it (%#) it offers to add one", async (machines, words) => {
  const { onAddMachine } = show({ machines });
  await userEvent.type(name(), "Site");
  expect(start().disabled).toBe(true);
  expect(screen.getByTestId("coordinator-missing").textContent).toBe(words);
  await userEvent.click(screen.getByTestId("coordinator-missing"));
  expect(onAddMachine).toHaveBeenCalledOnce();
});

test("a broker without its GitHub App says so where the code stands", async () => {
  show({ app: false });
  await waitFor(() => expect(code()).toBe("CodeNeeds the GitHub App"));
});

test("a refusal is said over the button, and you can try again", async () => {
  const client = new FakeClient().fail("projectCreate", "unavailable", "Mini is offline", "away");
  const { onCreated } = show({ client });
  await userEvent.type(name(), "Site 2");
  await waitFor(() => expect(start().disabled).toBe(false));
  await userEvent.click(start());
  expect((await screen.findByTestId("create-failed")).textContent).toBe("Mini is offline");
  expect(onCreated).not.toHaveBeenCalled();
  expect(start().disabled).toBe(false);
});

test("the look you try on goes with the project", async () => {
  const { client } = show();
  await userEvent.type(name(), "Site 2");
  await userEvent.click(screen.getByTestId("project-look"));
  await userEvent.click(screen.getByTestId("look-crown"));
  await userEvent.click(screen.getByTestId("tint-rose"));
  await userEvent.keyboard("{Escape}");
  await waitFor(() => expect(screen.queryByTestId("look-sheet")).toBeNull());
  await userEvent.click(start());
  await waitFor(() => expect(client.sentOf("projectCreate")[0]?.avatar).toMatch(/^crown\.rose/));
});

test("on a phone Escape closes what lies on the page first, then the page", async () => {
  const { onClose } = show();
  await waitFor(() => expect(code()).toBe("CodeNew repository"));
  await userEvent.click(screen.getByTestId("project-code"));
  await userEvent.keyboard("{Escape}");
  await waitFor(() => expect(screen.queryByTestId("code-sheet")).toBeNull());
  expect(onClose).not.toHaveBeenCalled();
  await userEvent.keyboard("{Escape}");
  expect(onClose).toHaveBeenCalledOnce();
});

test("in a wide window it is one dialog that turns to its code and back, and Not Now leaves it", async () => {
  const { onClose } = show({ wide: true, later: true });
  await waitFor(() => expect(code()).toBe("CodeNew repository"));
  await userEvent.click(screen.getByTestId("project-code"));
  expect(screen.getByRole("dialog", { name: "Code" })).toBeTruthy();
  await userEvent.click(screen.getByTestId("sheet-back"));
  expect(screen.getByRole("dialog", { name: "New Project" })).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Not Now" }));
  expect(onClose).toHaveBeenCalledOnce();
});
