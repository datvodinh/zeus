import { screen } from "@testing-library/react";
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
