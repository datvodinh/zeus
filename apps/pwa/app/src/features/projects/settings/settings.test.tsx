import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { closeProjectSettings, openProjectSettings } from "../../../lib/projectSettings.ts";
import { hideToast, takeToastAction, useToast } from "../../../lib/toast.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { project, renderScreen, type Shell } from "../../../test/render.tsx";
import { fleetView, machineVm } from "../../../test/vm.ts";
import { ProjectSettingsPage } from "./Pages.tsx";
import { ProjectSettingsHost } from "./Popped.tsx";

beforeEach(() => history.replaceState(null, "", "/p/p1/settings"));

afterEach(() => {
  act(closeProjectSettings);
  hideToast();
});

const Said = () => <output data-testid="said">{useToast()?.text}</output>;

const fleet = fleetView({
  machines: [
    machineVm({ id: "m1", name: "Studio" }),
    machineVm({ id: "m2", name: "Mini" }),
    machineVm({ id: "m3", name: "Linux" }),
    machineVm({ id: "m4", name: "waiting", status: "pending" }),
    machineVm({ id: "m5", name: "db", role: "capability" }),
  ],
});

const site = project({
  instructions: "Be brief",
  repository: "acme/site",
  coordinatorMachine: "m1",
  machines: ["m2"],
  machinesOnce: ["m3"],
  avatar: "chef.sky.mug",
});

function show(shell: Shell = {}) {
  const client = (shell.client ?? new FakeClient()).on("backupList", () => ({ case: "backups", value: {} }));
  client.fleet = fleet;
  const reloadProjects = vi.fn();
  renderScreen(
    <>
      {shell.wide ? (
        <>
          <button type="button" data-testid="project-name-capsule">
            Site
          </button>
          <ProjectSettingsHost />
        </>
      ) : (
        <ProjectSettingsPage project="p1" part={location.pathname.split("/")[4]} />
      )}
      <Said />
    </>,
    { projects: [site], ...shell, client, reloadProjects },
  );
  return { client, reloadProjects };
}

const row = (id: string) => screen.getByTestId(id).textContent;

test("the page tells the code and the machine it runs on", () => {
  show();
  expect(row("project-code")).toBe("Codeacme/site");
  expect(row("project-machines")).toBe("MachinesStudio");
});

test("a project without a repository chooses it here, also once the card in its chat is closed", async () => {
  const client = new FakeClient().on("repositoryList", () => ({
    case: "repositories",
    value: { app: true, owners: ["acme"], repositories: [{ name: "acme/site", private: true, takenBy: "" }] },
  }));
  show({ client, projects: [project({ closed: ["repository"] })] });
  expect(row("project-code")).toBe("CodeNone");
  await userEvent.click(screen.getByTestId("project-code"));
  await userEvent.click(await screen.findByRole("radio", { name: /site/ }));
  await userEvent.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(screen.queryByTestId("choose-repository-sheet")).toBeNull());
  expect(client.sentOf("projectUpdate")).toEqual([expect.objectContaining({ repository: "acme/site" })]);
});

test("a new name is saved when you leave its field, with all the project already has", async () => {
  const { client, reloadProjects } = show();
  const name = screen.getByTestId("project-name");
  await userEvent.clear(name);
  await userEvent.type(name, "Landing{Enter}");
  await waitFor(() => expect(reloadProjects).toHaveBeenCalledOnce());
  expect(client.sentOf("projectUpdate")).toEqual([
    expect.objectContaining({ id: "p1", name: "Landing", instructions: "Be brief" }),
  ]);
});

test("an empty name is not saved, and a refused one goes back with the reason", async () => {
  const { client } = show({
    client: new FakeClient().fail("projectUpdate", "invalid", "That name is taken"),
  });
  const name = screen.getByTestId<HTMLInputElement>("project-name");
  await userEvent.clear(name);
  await userEvent.tab();
  expect(name.value).toBe("Site");
  expect(client.sentOf("projectUpdate")).toEqual([]);
  await userEvent.clear(name);
  await userEvent.type(name, "Docs{Enter}");
  await waitFor(() => expect(row("said")).toBe("That name is taken"));
  expect(name.value).toBe("Site");
});

test("trying looks on sends only the last one, and at once when you leave", async () => {
  const { client } = show();
  await userEvent.click(screen.getByTestId("project-look"));
  await userEvent.click(screen.getByTestId("look-crown"));
  await userEvent.click(screen.getByTestId("tint-rose"));
  await userEvent.click(screen.getByTestId("rack-item"));
  await userEvent.click(screen.getByTestId("look-duck"));
  expect(client.sentOf("projectUpdate")).toEqual([]);
  await waitFor(() => expect(client.sentOf("projectUpdate")).toHaveLength(1));
  expect(client.sentOf("projectUpdate")[0]).toMatchObject({ avatar: "crown.rose.duck", name: "Site" });
});

test("the Machines page lists only machines that can work, the one that runs the project among them", () => {
  history.replaceState(null, "", "/p/p1/settings/machines");
  show();
  expect(
    [...screen.getByTestId("project-access").querySelectorAll("[data-testid^=access-]")].map(
      (r) => (r as HTMLElement).dataset.testid,
    ),
  ).toEqual(["access-m2", "access-m3"]);
  expect(row("coordinator-now")).toBe("StudioRuns this project");
});

test("in a wide window the address opens the settings under the chat's name, and Back returns to them", async () => {
  show({ wide: true });
  expect((await screen.findByTestId("project-settings")).getAttribute("aria-label")).toBe("Site, settings");
  expect(location.pathname).toBe("/p/p1");
  await userEvent.click(screen.getByTestId("project-machines"));
  expect(screen.getByTestId("project-access")).toBeTruthy();
  await userEvent.click(screen.getByTestId("settings-back"));
  expect(screen.getByTestId("project-name")).toBeTruthy();
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByTestId("project-settings")).toBeNull();
});

test("the address of its Machines opens there in a wide window, and the next opening starts at the front", async () => {
  history.replaceState(null, "", "/p/p1/settings/machines");
  show({ wide: true });
  expect(await screen.findByTestId("project-access")).toBeTruthy();
  act(closeProjectSettings);
  act(() => openProjectSettings("p1"));
  expect(screen.getByTestId("project-name")).toBeTruthy();
});

test("a pull request into main closes the settings over it", async () => {
  const client = new FakeClient().on("integrationGet", () => ({
    case: "integration",
    value: {
      project: "p1",
      repository: "acme/site",
      base: "main",
      branch: "zeus/integration",
      ahead: 2,
      pullRequest: { number: 12 },
    },
  }));
  show({ wide: true, client });
  await userEvent.click(await screen.findByTestId("integration-pull"));
  expect(screen.queryByTestId("project-settings")).toBeNull();
  expect(location.pathname).toBe("/p/p1/pr/acme/site/12");
});

test("Archive closes the settings at once and can be undone", async () => {
  const { client } = show({ wide: true });
  await userEvent.click(await screen.findByTestId("project-archive"));
  expect(screen.queryByTestId("project-settings")).toBeNull();
  await waitFor(() => expect(row("said")).toBe("Archived"));
  act(() => void takeToastAction());
  expect(client.sentOf("projectFlags")).toEqual([
    { id: "p1", archived: true },
    { id: "p1", archived: false },
  ]);
});
