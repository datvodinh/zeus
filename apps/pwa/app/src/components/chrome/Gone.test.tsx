import { cleanup, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { Empty } from "./Empty.tsx";
import { Gone } from "./Gone.tsx";

const host = (name: string, online: boolean) =>
  machineVm({ id: `m-${name}`, name, online, hostedProjects: [`p-${name}`] });

const fleet = (...machines: ReturnType<typeof host>[]) => {
  const c = new FakeClient();
  c.fleet = fleetView({ machines });
  return c;
};

test.each([
  ["Thread", [host("box", true)], "This thread is gone"],
  ["Thread", [host("box", false), host("mac", true)], "This thread can’t be read while box is offline"],
  [
    "Schedule",
    [host("box", false), host("mac", false)],
    "This schedule can’t be read while box and mac are offline",
  ],
  ["Agent", [host("box", false)], "This agent is gone"],
  ["Schedule", [{ ...host("box", false), status: "revoked" }], "This schedule is gone"],
])("what a machine that is off keeps is not called gone: %s, %#", (what, machines, says) => {
  renderScreen(<Gone what={what} home="/" />, { client: fleet(...machines) });
  expect(screen.getByTestId("gone").textContent).toContain(says);
});

const showEmpty = (online: boolean) =>
  renderScreen(<Empty project="p1" words="No threads yet" item="pencil" testId="empty" />, {
    client: fleet(host("box", online)),
    projects: [project({ id: "p1", coordinatorMachine: "m-box" })],
  });

test("an empty list of a project whose machine is off says that it is", () => {
  showEmpty(true);
  expect(screen.getByTestId("empty").textContent).toBe("No threads yet");
  cleanup();
  showEmpty(false);
  expect(screen.getByTestId("empty").textContent).toBe("box is offline");
});
