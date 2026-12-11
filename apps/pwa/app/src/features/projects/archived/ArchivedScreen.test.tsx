import { act, fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { ContextMenuHost } from "../../../components/menu/ContextMenu.tsx";
import { closeMenu } from "../../../components/menu/menu.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { project, renderScreen } from "../../../test/render.tsx";
import { fleetView, machineVm } from "../../../test/vm.ts";
import { ArchivedEntry } from "./ArchivedEntry.tsx";
import { ArchivedScreen } from "./ArchivedScreen.tsx";
import { deleteWords } from "./DeleteSheet.tsx";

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
  renderScreen(
    <>
      <ArchivedScreen />
      <ContextMenuHost />
    </>,
    { client, archived: [test1, old], reloadProjects: reload },
  );
  return { client, reload };
}

const rows = () => screen.getAllByTestId("archived-row");
const menuOf = (i: number) => fireEvent.contextMenu(rows()[i] as HTMLElement, { clientX: 10, clientY: 10 });

test("the list has the archived projects newest first, each with its Mochi, last message and date", () => {
  show();
  expect(rows().map((r) => r.querySelector(".pname")?.textContent)).toEqual(["Old landing", "Test project"]);
  expect(rows()[0]?.querySelector(".pv")?.textContent).toBe("Coordinator: The redirect is live.");
  expect(rows()[1]?.querySelector(".pv")?.textContent).toBe("You: try a hello world");
  expect(rows()[0]?.querySelector(".ptime")?.textContent).not.toBe("");
});

test("Unarchive sends the flag and reloads the lists", async () => {
  const { client, reload } = show();
  menuOf(0);
  await userEvent.click(screen.getByTestId("hold-unarchive-project"));
  expect(client.sentOf("projectFlags")).toEqual([{ id: "p_old", archived: false }]);
  expect(reload).toHaveBeenCalled();
});

test("Delete Project opens the dialog with what goes and what stays; Cancel sends nothing", async () => {
  const { client } = show();
  menuOf(1);
  const del = screen.getByTestId("hold-delete-project");
  expect(del.textContent).toContain("Delete Project…");
  await userEvent.click(del);
  const sheet = screen.getByTestId("delete-sheet");
  expect(screen.getByRole("dialog", { name: "Delete Test project?" })).toBeTruthy();
  expect(sheet.textContent).toContain(
    "Its chat, threads, files, schedules and memory go, on linux-01 and its standby, and so does its backup. This can't be undone.",
  );
  expect(sheet.textContent).toContain("The repository acme/test-project on GitHub is not touched.");
  await userEvent.click(within(sheet).getByTestId("delete-cancel"));
  expect(screen.queryByTestId("delete-sheet")).toBeNull();
  expect(client.sentOf("projectDelete")).toEqual([]);
});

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

test("the words leave out a computer the app does not know and a repository there is none of", () => {
  expect(deleteWords(project({ coordinatorMachine: "m9" }), {}).goes).toBe(
    "Its chat, threads, files, schedules and memory go, and so does its backup. This can't be undone.",
  );
  expect(deleteWords(project({ coordinatorMachine: "m1" }), { m1: "mac" }).goes).toContain(
    ", on mac, and so",
  );
  expect(deleteWords(project({}), {}).stays).toBe("");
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
