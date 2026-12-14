import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { closeProjectSettings, openProjectSettings } from "../../lib/projectSettings.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { ProjectSettingsHost } from "./ProjectSettings.tsx";

afterEach(() => closeProjectSettings());

function show(client = new FakeClient()) {
  client.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio" })] });
  const reload = vi.fn();
  const p = project({
    name: "Site",
    instructions: "Be brief",
    repos: ["acme/site"],
    sessionVisibility: "tree",
    avatar: "chef-2",
    coordinatorMachine: "m1",
  });
  renderScreen(<ProjectSettingsHost />, { client, projects: [p], reloadProjects: reload });
  return { client, reload };
}

const save = () => screen.getByTestId("sheet-primary");

test("nothing is drawn until the capsule opens it", () => {
  show();
  expect(screen.queryByTestId("project-settings")).toBeNull();
});

test("it opens filled from the project, with Save off until something changes", () => {
  show();
  openProjectSettings("p1");
  return waitFor(() => {
    expect(screen.getByTestId<HTMLInputElement>("project-name").value).toBe("Site");
    expect(screen.getByTestId<HTMLTextAreaElement>("project-instructions").value).toBe("Be brief");
    expect(screen.getByText("acme/site")).toBeTruthy();
    expect(screen.getByTestId("project-coordinator").textContent).toContain("Studio");
    expect(screen.getByTestId("mascot-chef").getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByTestId("mascot-fill-2").getAttribute("aria-pressed")).toBe("true");
    expect(save()).toHaveProperty("disabled", true);
  });
});

test("a new Mochi saves with project.update, keeping the rest, and closes", async () => {
  const user = userEvent.setup();
  const { client, reload } = show();
  openProjectSettings("p1");
  await user.click(await screen.findByTestId("mascot-goggles"));
  await user.click(screen.getByTestId("mascot-fill-3"));
  await user.click(save());
  await waitFor(() => expect(screen.queryByTestId("project-settings")).toBeNull());
  expect(client.sentOf("projectUpdate")).toEqual([
    expect.objectContaining({
      id: "p1",
      name: "Site",
      instructions: "Be brief",
      repos: ["acme/site"],
      sessionVisibility: "tree",
      avatar: "goggles-3",
    }),
  ]);
  expect(reload).toHaveBeenCalled();
});

test("a refused save shows the broker's words and keeps the sheet", async () => {
  const user = userEvent.setup();
  show(new FakeClient().fail("projectUpdate", "invalid", "That name is taken"));
  openProjectSettings("p1");
  const name = await screen.findByTestId("project-name");
  await user.clear(name);
  await user.type(name, "Docs");
  await user.click(save());
  expect((await screen.findByTestId("project-error")).textContent).toBe("That name is taken");
  expect(screen.getByTestId("project-settings")).toBeTruthy();
});

test("an empty name cannot be saved", async () => {
  const user = userEvent.setup();
  show();
  openProjectSettings("p1");
  await user.clear(await screen.findByTestId("project-name"));
  expect(save()).toHaveProperty("disabled", true);
});

test("the Coordinator row closes the sheet and opens the Coordinator page", async () => {
  show();
  openProjectSettings("p1");
  await userEvent.click(await screen.findByTestId("project-coordinator"));
  expect(location.pathname).toBe("/p/p1/coordinator");
  expect(screen.queryByTestId("project-settings")).toBeNull();
});

test("the name fills its row from the left, as the instructions do", async () => {
  show();
  openProjectSettings("p1");
  const name = await screen.findByTestId<HTMLInputElement>("project-name");
  expect(name.style.textAlign).toBe("left");
  expect(name.parentElement?.className).toBe("mcell");
});
