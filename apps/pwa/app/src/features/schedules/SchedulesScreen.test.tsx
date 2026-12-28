import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { clearLater } from "../../lib/later.ts";
import { match, usePath } from "../../lib/router.ts";
import { hideToast, takeToastAction, useToast } from "../../lib/toast.ts";
import { at, schedule, scheduleRun } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { SchedulesScreen } from "./SchedulesScreen.tsx";

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  clearLater();
  hideToast();
  vi.useRealTimers();
});

const nightly = schedule({ name: "Nightly", nextRunMs: BigInt(at(2026, 3, 11, 8)) });
const weekly = schedule({ id: "s2", name: "Report", state: "paused", cron: "0 9 * * 1", kind: "agent" });

function Schedules() {
  const path = usePath();
  const at1 = match("/p/:p/schedules/:id/runs/:run", path) ?? match("/p/:p/schedules/:id", path);
  return (
    <>
      <SchedulesScreen project="p1" id={at1?.id} run={at1?.run} />
      <output data-testid="said">{useToast()?.text}</output>
    </>
  );
}

function show(
  path = "",
  { list = [nightly, weekly], runs = [scheduleRun()], client = new FakeClient() } = {},
) {
  history.replaceState(null, "", `/p/p1/schedules${path}`);
  client
    .on("scheduleList", () => ({ case: "schedules", value: { schedules: list } }))
    .on("scheduleRuns", () => ({ case: "scheduleHistory", value: { runs } }));
  return renderScreen(<Schedules />, { client });
}

const said = () => screen.getByTestId("said").textContent;

test("a project's schedules, the next first; the paused say so", async () => {
  show();
  const rows = await screen.findAllByTestId("schedule-row");
  expect(rows.map((r) => r.textContent)).toEqual(["8:00NightlyEvery day", "9:00ReportPaused"]);
  await userEvent.click(rows[1] as HTMLElement);
  expect(location.pathname).toBe("/p/p1/schedules/s2");
});

test("the empty page waits until the list is there", async () => {
  show("", { list: [] });
  expect(screen.queryByTestId("schedules-empty")).toBeNull();
  expect(await screen.findByTestId("schedules-empty")).toBeTruthy();
});

test("a new time is saved once, when you leave it; the next run follows from it", async () => {
  const c = show("/s1");
  const time = await screen.findByRole("textbox", { name: "At" });
  await userEvent.type(time, "7:30");
  expect(c.sentOf("scheduleSet")).toEqual([]);
  await userEvent.keyboard("{Enter}");
  await waitFor(() => expect(c.sentOf("scheduleSet")).toHaveLength(1));
  expect(c.sentOf("scheduleSet")[0].schedule).toMatchObject({ id: "s1", cron: "30 7 * * *", every: "" });
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Notify me" }), "always");
  expect(c.sentOf("scheduleSet")[1].schedule).toMatchObject({ notify: "always" });
});

test("its words, its name, its machine and its limit are changed where they stand", async () => {
  const client = new FakeClient();
  client.fleet = fleetView({
    machines: [machineVm(), machineVm({ id: "m2", name: "New", status: "pending" })],
  });
  const c = show("/s1", { client });
  const words = await screen.findByRole("textbox", { name: "The command" });
  await userEvent.clear(words);
  await userEvent.tab();
  expect(c.sentOf("scheduleSet")).toEqual([]);
  await userEvent.type(words, " all");
  await userEvent.tab();
  await userEvent.type(screen.getByTestId("schedule-name"), " build{Enter}");
  const on = screen.getByRole<HTMLSelectElement>("combobox", { name: "Machine" });
  expect([...on.options].map((o) => o.text)).toEqual(["Any machine", "Studio"]);
  await userEvent.selectOptions(on, "Studio");
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Time limit" }), "1800");
  await waitFor(() => expect(c.sentOf("scheduleSet")).toHaveLength(4));
  const sent = c.sentOf("scheduleSet").map((x) => x.schedule);
  expect(sent).toMatchObject([
    { run: "make build all" },
    { name: "Nightly build" },
    { machine: "Studio" },
    { timeoutS: 1800 },
  ]);
});

test("Run Now asks for a run and reads the history again; a paused one resumes instead", async () => {
  const c = show("/s1");
  await userEvent.click(await screen.findByTestId("run-now"));
  expect(c.sentOf("scheduleAct")).toEqual([{ id: "s1", action: "run_now" }]);
  await waitFor(() => expect(c.sentOf("scheduleRuns")).toHaveLength(2));
  act(() => {
    history.replaceState(null, "", "/p/p1/schedules/s2");
    window.dispatchEvent(new PopStateEvent("popstate"));
  });
  await userEvent.click(await screen.findByTestId("resume"));
  expect(c.sentOf("scheduleAct")[1]).toEqual({ id: "s2", action: "resume" });
});

test("a refused action says why and reads nothing again", async () => {
  const c = show("/s1", { client: new FakeClient().fail("scheduleAct", "denied", "The machine is offline") });
  await userEvent.click(await screen.findByTestId("run-now"));
  await waitFor(() => expect(said()).toBe("The machine is offline"));
  expect(c.sentOf("scheduleList")).toHaveLength(1);
});

test("a deleted schedule goes at once and comes back by Undo; it is sent when Undo is over", async () => {
  localStorage.setItem("e2eUndoSeconds", "60");
  const c = show("/s1");
  await userEvent.click(await screen.findByTestId("schedule-more"));
  await userEvent.click(screen.getByTestId("delete"));
  expect(location.pathname).toBe("/p/p1/schedules");
  expect(screen.getAllByTestId("schedule-row")).toHaveLength(1);
  act(() => void takeToastAction());
  expect(screen.getAllByTestId("schedule-row")).toHaveLength(2);
  expect(c.sentOf("scheduleAct")).toEqual([]);
  localStorage.setItem("e2eUndoSeconds", "0.01");
  await userEvent.click(screen.getAllByTestId("schedule-row")[0] as HTMLElement);
  await userEvent.click(screen.getByTestId("schedule-more"));
  await userEvent.click(screen.getByTestId("delete"));
  await waitFor(() => expect(c.sentOf("scheduleAct")).toEqual([{ id: "s1", action: "delete" }]));
  localStorage.removeItem("e2eUndoSeconds");
});

const runs = [
  scheduleRun({
    id: "r1",
    forMs: BigInt(at(2026, 3, 9, 8)),
    startedMs: 1000n,
    endedMs: 31_000n,
    log: "one\ntwo\n",
  }),
  scheduleRun({ id: "r2", forMs: BigInt(at(2026, 3, 10, 8)), state: "failed", exitCode: 3, thread: "t8" }),
];

test("runs are listed newest first, each with its day and how it went", async () => {
  show("/s1", { runs });
  const rows = await screen.findAllByTestId("run-row");
  expect(rows.map((r) => r.textContent)).toEqual(["Today 8:00Failed, exit 3", "Yesterday 8:0030 s"]);
});

test.each([
  ["script", "/p/p1/schedules/s1/runs/r2"],
  ["agent", "/t/t8"],
])("the run of %s opens %s", async (kind, path) => {
  show("/s1", { runs, list: [schedule({ kind })] });
  await userEvent.click((await screen.findAllByTestId("run-row"))[0] as HTMLElement);
  expect(location.pathname).toBe(path);
});

test("a run's page shows what it printed, and Run Again returns to its schedule", async () => {
  const c = show("/s1/runs/r1", { runs });
  const page = await screen.findByTestId("run-log");
  expect(page.querySelector("pre")?.textContent).toBe("one\ntwo");
  expect(page.textContent).toContain("Done in 30 s");
  await userEvent.click(screen.getByTestId("run-again"));
  expect(c.sentOf("scheduleAct")).toEqual([{ id: "s1", action: "run_now" }]);
  await waitFor(() => expect(location.pathname).toBe("/p/p1/schedules/s1"));
});

test("a schedule that waits for you leads to the Inbox and can only be deleted", async () => {
  show("/s1", { list: [schedule({ state: "pending_approval" })], runs: [] });
  await userEvent.click(await screen.findByTestId("schedule-more"));
  expect(screen.getAllByRole("menuitem").map((i) => i.textContent)).toEqual(["Delete"]);
  await userEvent.keyboard("{Escape}");
  await userEvent.click(screen.getByRole("button", { name: "Open Inbox" }));
  expect(location.pathname).toBe("/inbox");
});
