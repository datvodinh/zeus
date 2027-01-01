import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../../test/fakeClient.ts";
import { project, renderScreen } from "../../../test/render.tsx";
import { ProjectSettingsPage } from "./Pages.tsx";

beforeEach(() => history.replaceState(null, "", "/p/p1/settings/reads"));

const site = project({ repository: "acme/site", readableRepositories: ["acme/lib"] });

const reach = {
  app: true,
  owners: ["acme"],
  repositories: [
    { name: "acme/site", private: true, takenBy: "p1" },
    { name: "acme/lib", private: true, takenBy: "" },
    { name: "Acme/Core", private: true, takenBy: "p2" },
  ],
};

function show(answered: string[], part: string | undefined = "reads") {
  const client = new FakeClient()
    .on("repositoryList", () => ({ case: "repositories", value: reach }))
    .on("projectUpdate", () => ({
      case: "project",
      value: { project: project({ repository: "acme/site", readableRepositories: answered }) },
    }));
  const reloadProjects = vi.fn();
  renderScreen(<ProjectSettingsPage project="p1" part={part} />, {
    projects: [site],
    client,
    reloadProjects,
  });
  return { client, reloadProjects };
}

async function addCore() {
  await userEvent.click(screen.getByTestId("readable-add"));
  await userEvent.click(await screen.findByRole("radio", { name: /core/i }));
  await userEvent.click(screen.getByTestId("sheet-primary"));
}

test("the settings say what else the project reads", () => {
  show([], "");
  expect(screen.getByTestId("project-reads").textContent).toBe("Also readsacme/lib");
});

test("another project's repository can be added, and those it has are not offered", async () => {
  const { client, reloadProjects } = show(["acme/lib", "acme/core"]);
  await userEvent.click(screen.getByTestId("readable-add"));
  expect(await screen.findAllByTestId("repo")).toHaveLength(1);
  await userEvent.click(screen.getByRole("radio", { name: /core/i }));
  await userEvent.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(screen.queryByTestId("readable-sheet")).toBeNull());
  expect(client.sentOf("projectUpdate")).toEqual([
    expect.objectContaining({ id: "p1", name: site.name, addReadable: ["Acme/Core"] }),
  ]);
  expect(reloadProjects).toHaveBeenCalledOnce();
});

test("a machine too old to keep it says so, and the sheet stays", async () => {
  const { reloadProjects } = show([]);
  await addCore();
  expect((await screen.findByRole("alert")).textContent).toMatch(/Update the machine/);
  expect(reloadProjects).not.toHaveBeenCalled();
});

test("one is taken back", async () => {
  const { client, reloadProjects } = show([]);
  await userEvent.click(screen.getByRole("button", { name: "Remove acme/lib" }));
  await waitFor(() => expect(reloadProjects).toHaveBeenCalledOnce());
  expect(client.sentOf("projectUpdate")).toEqual([expect.objectContaining({ removeReadable: ["acme/lib"] })]);
});
