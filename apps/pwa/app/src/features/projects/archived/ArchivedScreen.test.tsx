import { act, fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { closeMenu } from "../../../components/menu/menu.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { project, renderScreen } from "../../../test/render.tsx";
import { fleetView, machineVm } from "../../../test/vm.ts";
import { ArchivedEntry } from "./ArchivedEntry.tsx";
import { ArchivedScreen } from "./ArchivedScreen.tsx";

afterEach(() => act(() => closeMenu()));

const old = project({
  id: "p_old",
  name: "Old landing",
  createdMs: 1n,
  lastMessage: { from: "coordinator", text: "The redirect is live.", atMs: 2_000n },
});
const test1 = project({
  id: "p_test",
  name: "Test project",
  repository: "acme/test-project",
  coordinatorMachine: "m1",
  coordinatorStandby: "m2",
  lastMessage: { from: "user", text: "try a hello world", atMs: 1_000n },
});

function show(client = new FakeClient()) {
  client.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "linux-01" })] });
  const reload = vi.fn();
  renderScreen(<ArchivedScreen />, { client, archived: [test1, old], reloadProjects: reload });
  return { client, reload };
}

const rows = () => screen.getAllByTestId("archived-row");
const menuOf = (i: number) => fireEvent.contextMenu(rows()[i] as HTMLElement, { clientX: 10, clientY: 10 });

test("Delete sends project.delete and closes; a refusal shows its line over the buttons", async () => {
  const client = new FakeClient().fail(
    "projectDelete",
    "conflict",
    "Update linux-01 to delete this project",
    "update_computer",
  );
  show(client);
  menuOf(1);
  await userEvent.click(screen.getByTestId("hold-delete-project"));
  await userEvent.click(screen.getByTestId("delete-confirm"));
  expect(client.sentOf("projectDelete")).toEqual([{ id: "p_test" }]);
  expect((await screen.findByTestId("delete-error")).textContent).toBe(
    "Update linux-01 to delete this project",
  );
  client.on("projectDelete", () => undefined);
  await userEvent.click(screen.getByTestId("delete-confirm"));
  expect(screen.queryByTestId("delete-sheet")).toBeNull();
});

test("a press on an archived project opens what it can do", async () => {
  const { client } = show();
  await userEvent.click(rows()[1] as HTMLElement);
  expect(screen.getByTestId("hold-delete-project")).toBeTruthy();
  await userEvent.click(screen.getByTestId("hold-unarchive-project"));
  expect(client.sentOf("projectFlags")).toEqual([{ id: "p_test", archived: false }]);
});

test("Projects ends with Archived and its count only when there are archived projects", async () => {
  renderScreen(<ArchivedEntry />, { archived: [] });
  expect(screen.queryByTestId("archived-entry")).toBeNull();
  renderScreen(<ArchivedEntry />, { archived: [old, test1] });
  const entry = screen.getByTestId("archived-entry");
  expect(entry.textContent).toContain("Archived");
  expect(entry.textContent).toContain("2");
  await userEvent.click(entry);
  expect(window.location.hash || window.location.pathname).toContain("archived");
});
