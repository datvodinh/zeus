import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { at, schedule, scheduleRun } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { AgendaScreen } from "./AgendaScreen.tsx";

const ms = (day: number, hour: number, minute = 0) => BigInt(at(2026, 3, day, hour, minute));

beforeEach(() => {
  history.replaceState(null, "", "/schedules");
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  vi.useRealTimers();
});

function show(list: ReturnType<typeof schedule>[], wide = false) {
  const client = new FakeClient()
    .on("scheduleList", () => ({ case: "schedules", value: { schedules: list } }))
    .on("scheduleSet", () => ({ case: "schedule", value: schedule({ id: "s9", project: "p1" }) }));
  return renderScreen(<AgendaScreen />, {
    client,
    wide,
    projects: [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Docs" })],
  });
}

const rows = async () => (await screen.findAllByTestId("agenda-row")).map((r) => r.textContent);

const agent = schedule({
  id: "a",
  kind: "agent",
  name: "Triage",
  recent: [scheduleRun({ id: "r1", state: "running", startedMs: ms(10, 11, 55), thread: "t5" })],
});
const broken = schedule({
  id: "b",
  kind: "agent",
  name: "Links",
  recent: [scheduleRun({ id: "r2", state: "failed", exitCode: 2, forMs: ms(10, 6), thread: "t7" })],
  upcomingMs: [ms(11, 6)],
});

test("on a phone the day goes from what ran through now to what comes", async () => {
  show([agent, broken, schedule({ id: "c", name: "Deploy", project: "p2", state: "pending_approval" })]);
  expect(await rows()).toEqual([
    "6:00LinksFailed, exit 2",
    "11:55TriageRunning",
    "6:00LinksEvery day",
    "DeployWaits for you in the Inbox",
  ]);
  expect(screen.getByTestId("agenda-now").textContent).toBe("12:00");
});

test("a run at work opens its thread, a failed one its schedule", async () => {
  show([agent, broken]);
  await rows();
  await userEvent.click(screen.getAllByTestId("agenda-row")[1] as HTMLElement);
  expect(location.pathname).toBe("/t/t5");
  await userEvent.click(screen.getAllByTestId("agenda-row")[0] as HTMLElement);
  expect(location.pathname).toBe("/schedules/p1/b");
});

test("a held row runs its schedule or pauses it; one that waits for you has no menu", async () => {
  const c = show([broken, schedule({ id: "c", name: "Deploy", state: "pending_approval" })]);
  await rows();
  const [links, , deploy] = screen.getAllByTestId("agenda-row");
  fireEvent.contextMenu(deploy as HTMLElement);
  expect(screen.queryByTestId("schedule-menu")).toBeNull();
  fireEvent.contextMenu(links as HTMLElement);
  expect(screen.getAllByRole("menuitem").map((i) => i.textContent)).toEqual(["Run Now", "Pause"]);
  await userEvent.click(screen.getByTestId("hold-pause"));
  expect(c.sentOf("scheduleAct")).toEqual([{ id: "b", action: "pause" }]);
  await waitFor(() => expect(c.sentOf("scheduleList")).toHaveLength(2));
});

test("a wide window shows every schedule in one table, the next first and the paused last", async () => {
  show([schedule({ id: "p", name: "Old", state: "paused" }), { ...broken, nextRunMs: ms(11, 6) }], true);
  expect((await rows()).map((r) => r.replaceAll(/\s+/g, " "))).toEqual([
    "LinksSiteTomorrow 6:00Every day",
    "OldSitePausedEvery day",
  ]);
});

test("with nothing scheduled it offers the first one, for the first project until you choose", async () => {
  const c = show([]);
  await userEvent.click(await screen.findByTestId("new-schedule-zero"));
  await userEvent.type(screen.getByTestId("schedule-what"), "Check the links");
  expect(screen.getByRole<HTMLSelectElement>("combobox", { name: "Project" }).value).toBe("p1");
  await userEvent.selectOptions(screen.getByTestId("schedule-project"), "p2");
  await userEvent.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(screen.queryByTestId("new-schedule-sheet")).toBeNull());
  expect(c.sentOf("scheduleSet")[0].schedule.project).toBe("p2");
  expect(c.sentOf("scheduleList")).toHaveLength(2);
});
