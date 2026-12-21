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

function machines(client = new FakeClient()) {
  client.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio" }),
      machineVm({ id: "m2", name: "mac-mini" }),
      machineVm({ id: "m3", name: "linux-02" }),
      machineVm({ id: "m4", name: "render" }),
      machineVm({ id: "m5", name: "waiting", status: "pending" }),
      machineVm({ id: "m6", name: "db", role: "capability" }),
    ],
  });
  const p = project({ coordinatorMachine: "m1", machines: ["m2"], machinesOnce: ["m3"] });
  renderScreen(<ProjectSettingsHost />, { client, projects: [p] });
  openProjectSettings("p1");
  return client;
}

const cellsOf = (group: HTMLElement) => [...group.querySelectorAll(".mcell")].map((c) => c.textContent);

test("Machines lists every computer that runs threads with what this project may do there", async () => {
  machines();
  const group = await screen.findByTestId("project-machines");
  expect(cellsOf(group)).toEqual([
    "StudioThe coordinator runs hereAlways",
    "mac-miniAlwaysAlwaysAsk",
    "linux-02This threadAlwaysThis threadAsk",
    "renderAskAlwaysAsk",
  ]);
  expect(screen.getByTestId("access-m1").querySelector("select")).toBeNull();
  expect(save().hasAttribute("disabled")).toBe(true);
});

test("Save allows what you set to Always and takes back what you set to Ask, and nothing you left alone", async () => {
  const user = userEvent.setup();
  const client = machines();
  await user.selectOptions(await screen.findByTestId("access-m4"), "always");
  await user.selectOptions(screen.getByTestId("access-m2"), "ask");
  await user.selectOptions(screen.getByTestId("access-m3"), "ask");
  await user.selectOptions(screen.getByTestId("access-m3"), "always");
  await user.selectOptions(screen.getByTestId("access-m2"), "always");
  await user.click(save());
  const sent = client.sentOf("projectUpdate")[0] as Record<string, unknown>;
  expect(sent.allowMachines).toEqual(["m4", "m3"]);
  expect(sent.revokeMachines).toEqual([]);
  expect("machines" in sent).toBe(false);
});

test("taking a machine back needs no passkey and is sent with the save", async () => {
  const user = userEvent.setup();
  const client = machines();
  await user.selectOptions(await screen.findByTestId("access-m2"), "ask");
  await user.click(save());
  const sent = client.sentOf("projectUpdate")[0] as Record<string, unknown>;
  expect([sent.allowMachines, sent.revokeMachines]).toEqual([[], ["m2"]]);
});
