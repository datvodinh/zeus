import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { at, schedule, scheduleRun } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { AgendaScreen } from "./AgendaScreen.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

const ms = (day: number, hour: number, minute = 0) => BigInt(at(2026, 3, day, hour, minute));

beforeEach(() => {
  vi.mocked(toast).mockClear();
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  vi.useRealTimers();
});

function show(list: ReturnType<typeof schedule>[], client = new FakeClient()) {
  client.on("scheduleList", () => ({ case: "schedules", value: { schedules: list } }));
  renderScreen(<AgendaScreen />, {
    client,
    projects: [project({ id: "p1", name: "Site" }), project({ id: "p2", name: "Docs" })],
  });
  return { client, user: userEvent.setup() };
}

const groups = () =>
  [...screen.getByTestId("agenda").querySelectorAll(".agroup")].map((g) => ({
    head: g.querySelector(".mh")?.textContent,
    rows: within(g as HTMLElement)
      .getAllByTestId("agenda-row")
      .map((r) => r.textContent),
  }));

test("asks for every project's schedules and watches each project's stream", async () => {
  const { client } = show([]);
  await screen.findByTestId("agenda-empty");
  expect(client.sentOf("scheduleList")).toEqual([{ project: "" }]);
  expect([...client.watched.keys()]).toEqual(["schedules:p1", "schedules:p2"]);
});

test("with no schedules the empty scene offers New Schedule, which opens the sheet for the first project", async () => {
  const { client, user } = show([]);
  client.on("scheduleSet", () => ({ case: "schedule", value: schedule() }));
  await user.click(await screen.findByTestId("new-schedule-zero"));
  await user.type(screen.getByLabelText("Name"), "N");
  await user.type(screen.getByLabelText("Script"), "x");
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(screen.queryByTestId("new-schedule-sheet")).toBeNull());
  expect(client.sentOf("scheduleSet")[0].schedule.project).toBe("p1");
  expect(client.sentOf("scheduleList")).toHaveLength(2);
});

test("upcoming runs are grouped into Later today and Tomorrow in time order, with project and label", async () => {
  show([
    schedule({
      id: "s1",
      name: "Build",
      project: "p1",
      label: "Hourly",
      upcomingMs: [ms(10, 15), ms(11, 9)],
    }),
    schedule({ id: "s2", name: "Report", project: "p2", label: "", upcomingMs: [ms(10, 13, 30), ms(12, 9)] }),
  ]);
  await screen.findAllByTestId("agenda-row");
  expect(groups()).toEqual([
    { head: "Later today", rows: ["13:30ReportDocs", "15:00BuildSite · Hourly"] },
    { head: "Tomorrow", rows: ["09:00BuildSite · Hourly"] },
  ]);
});

test("running and queued runs are listed under Now with the machine that runs them", async () => {
  show([
    schedule({
      name: "Build",
      recent: [
        scheduleRun({ id: "r1", state: "running", startedMs: ms(10, 11, 55), machineName: "Studio" }),
        scheduleRun({ id: "r2", state: "queued", forMs: ms(10, 11, 58) }),
      ],
    }),
  ]);
  await screen.findAllByTestId("agenda-row");
  expect(groups()).toEqual([{ head: "Now", rows: ["11:55BuildRunning · Studio", "11:58BuildRunning"] }]);
});

test("today's successes are folded behind a count that opens and closes, newest first", async () => {
  const { user } = show([
    schedule({
      name: "Build",
      recent: [
        scheduleRun({ id: "r2", state: "succeeded", forMs: ms(10, 9) }),
        scheduleRun({ id: "r1", state: "succeeded", forMs: ms(10, 7) }),
        scheduleRun({ id: "r0", state: "succeeded", forMs: ms(9, 9) }),
      ],
    }),
  ]);
  const fold = await screen.findByTestId("earlier-runs");
  expect(fold.textContent).toBe("2 earlier runs succeeded");
  expect(screen.queryAllByTestId("agenda-row")).toHaveLength(0);
  await user.click(fold);
  expect(screen.getAllByTestId("agenda-row").map((r) => r.textContent)).toEqual([
    "09:00BuildSucceeded",
    "07:00BuildSucceeded",
  ]);
  await user.click(fold);
  expect(screen.queryAllByTestId("agenda-row")).toHaveLength(0);
});

test("a single success is counted in the singular", async () => {
  show([schedule({ recent: [scheduleRun({ state: "succeeded", forMs: ms(10, 9) })] })]);
  expect((await screen.findByTestId("earlier-runs")).textContent).toBe("1 earlier run succeeded");
});

test.each([
  [{ state: "failed", exitCode: 2 }, "Failed · exit 2"],
  [{ state: "failed", exitCode: 0 }, "Failed · failed"],
  [{ state: "timed_out", exitCode: 124 }, "Failed · timed out"],
])("a latest run %j within a day is pinned as %s", async (run, words) => {
  show([schedule({ name: "Build", recent: [scheduleRun({ ...run, forMs: ms(10, 6) })] })]);
  const pin = await screen.findByTestId("agenda-failed");
  expect(pin.querySelector(".arow")?.textContent).toBe(`06:00Build${words}`);
});

test("a failure older than a day, or one that is not the latest run, is not pinned", async () => {
  show([
    schedule({ id: "s1", recent: [scheduleRun({ id: "a", state: "failed", forMs: ms(9, 11, 59) })] }),
    schedule({
      id: "s2",
      recent: [
        scheduleRun({ id: "b", state: "skipped", forMs: ms(10, 9) }),
        scheduleRun({ id: "c", state: "failed", forMs: ms(10, 8) }),
      ],
    }),
  ]);
  expect((await screen.findByText("Nothing runs today or tomorrow")).className).toBe("aquiet");
  expect(screen.queryByTestId("agenda-pinned")).toBeNull();
});

test("Run Again on a failure sends run_now, says so and reloads", async () => {
  const { client, user } = show([
    schedule({ id: "s3", name: "Build", recent: [scheduleRun({ state: "failed", forMs: ms(10, 6) })] }),
  ]);
  await user.click(await screen.findByTestId("run-again"));
  expect(client.sentOf("scheduleAct")).toEqual([{ id: "s3", action: "run_now" }]);
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Running Build"));
  await waitFor(() => expect(client.sentOf("scheduleList")).toHaveLength(2));
});

test("a refused Run Again shows the broker's reason and does not reload", async () => {
  const client = new FakeClient().fail("scheduleAct", "denied", "The machine is offline");
  const { user } = show([schedule({ recent: [scheduleRun({ state: "failed", forMs: ms(10, 6) })] })], client);
  await user.click(await screen.findByTestId("run-again"));
  await waitFor(() => expect(toast).toHaveBeenCalledWith("The machine is offline"));
  expect(client.sentOf("scheduleList")).toHaveLength(1);
});

test("a schedule that waits for approval is pinned without a time or Run Again, naming its project", async () => {
  show([schedule({ name: "Deploy", project: "p2", state: "pending_approval" })]);
  const pin = await screen.findByTestId("agenda-waiting");
  expect(pin.querySelector(".arow")?.textContent).toBe("—DeployAsks a question · Docs");
  expect(screen.queryByTestId("run-again")).toBeNull();
});

test("an agent's run opens its thread; a script's run, a failure and an upcoming run open the schedule", async () => {
  const { user } = show([
    schedule({
      id: "s1",
      project: "p2",
      kind: "agent",
      name: "Agent",
      recent: [scheduleRun({ id: "r1", state: "running", startedMs: ms(10, 11), thread: "t5" })],
    }),
    schedule({
      id: "s2",
      kind: "script",
      name: "Script",
      recent: [scheduleRun({ id: "r2", state: "running", startedMs: ms(10, 11, 30), thread: "t6" })],
    }),
    schedule({
      id: "s3",
      kind: "agent",
      name: "Broken",
      recent: [scheduleRun({ id: "r3", state: "failed", forMs: ms(10, 6), thread: "t7" })],
      upcomingMs: [ms(10, 18)],
    }),
  ]);
  const rows = await screen.findAllByTestId("agenda-row");
  await user.click(rows[0] as HTMLElement);
  expect(location.pathname).toBe("/t/t5");
  await user.click(rows[1] as HTMLElement);
  expect(location.pathname).toBe("/p/p1/schedules/s2");
  await user.click(rows[2] as HTMLElement);
  expect(location.pathname).toBe("/p/p1/schedules/s3");
  history.replaceState(null, "", "/");
  await user.click(within(screen.getByTestId("agenda-failed")).getByRole("button", { name: /Broken/ }));
  expect(location.pathname).toBe("/p/p1/schedules/s3");
});

test("schedules with nothing due say that nothing runs today or tomorrow", async () => {
  show([schedule({ upcomingMs: [ms(13, 9)] })]);
  expect(await screen.findByText("Nothing runs today or tomorrow")).toBeTruthy();
  expect(screen.queryByTestId("agenda-empty")).toBeNull();
});
