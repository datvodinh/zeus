import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { at, schedule, scheduleRun } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen, wrapper } from "../../test/render.tsx";
import { SchedulesScreen } from "./SchedulesScreen.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  vi.useRealTimers();
});

function client(
  list = [
    schedule({
      id: "s1",
      name: "Nightly build",
      nextRunMs: BigInt(at(2026, 3, 11, 8)),
      lastState: "succeeded",
    }),
    schedule({ id: "s2", name: "Weekly report", state: "paused", label: "Mondays at 09:00", kind: "agent" }),
  ],
): FakeClient {
  return new FakeClient()
    .on("scheduleList", () => ({ case: "schedules", value: { schedules: list } }))
    .on("scheduleRuns", () => ({ case: "scheduleHistory", value: { runs: [] } }));
}

const rows = () => screen.findAllByTestId("schedule-row");

test("lists the project's schedules with the next run, the last result and whether each is on", async () => {
  const c = renderScreen(<SchedulesScreen project="p1" />, { client: client() });
  const [a, b] = await rows();
  expect(a?.textContent).toBe("Nightly buildTomorrow 8:00 AM · Succeeded");
  expect(b?.textContent).toBe("Weekly reportMondays at 09:00 · Paused");
  expect(screen.getByRole("switch", { name: "Nightly build on" }).getAttribute("aria-checked")).toBe("true");
  expect(screen.getByRole("switch", { name: "Weekly report on" }).getAttribute("aria-checked")).toBe("false");
  expect(c.sentOf("scheduleList")).toEqual([{ project: "p1" }]);
  expect([...c.watched.keys()]).toEqual(["schedules:p1"]);
});

test("a project without schedules shows the empty scene only after the list loaded", async () => {
  renderScreen(<SchedulesScreen project="p1" />, { client: client([]) });
  expect(screen.queryByTestId("schedules-empty")).toBeNull();
  expect((await screen.findByTestId("schedules-empty")).textContent).toBe("No schedules yet");
});

test("turning a schedule off sends pause, turning one on sends resume, and the list reloads", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<SchedulesScreen project="p1" />, { client: client() });
  await rows();
  await user.click(screen.getByRole("switch", { name: "Nightly build on" }));
  await user.click(screen.getByRole("switch", { name: "Weekly report on" }));
  expect(c.sentOf("scheduleAct")).toEqual([
    { id: "s1", action: "pause" },
    { id: "s2", action: "resume" },
  ]);
  await waitFor(() => expect(c.sentOf("scheduleList")).toHaveLength(3));
  expect(location.pathname).toBe("/");
});

test("a refused action is told in a toast and the list is not reloaded", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<SchedulesScreen project="p1" />, {
    client: client().fail("scheduleAct", "denied", "Only the owner can pause this"),
  });
  await rows();
  await user.click(screen.getByRole("switch", { name: "Nightly build on" }));
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Only the owner can pause this"));
  expect(c.sentOf("scheduleList")).toHaveLength(1);
});

test("on the phone the list has no detail; a row opens the schedule's page", async () => {
  const user = userEvent.setup();
  renderScreen(<SchedulesScreen project="p1" />, { client: client() });
  const [first] = await rows();
  expect(screen.queryByTestId("schedule-detail")).toBeNull();
  await user.click(within(first as HTMLElement).getByText("Nightly build"));
  expect(location.pathname).toBe("/p/p1/schedules/s1");
});

test("on the phone a schedule's page shows its name as the title, its detail, and Back to the list", async () => {
  const user = userEvent.setup();
  renderScreen(<SchedulesScreen project="p1" id="s2" />, { client: client() });
  const detail = await screen.findByTestId("schedule-detail");
  expect(detail.textContent).toContain("Weekly report");
  expect(screen.getByTestId("title").textContent).toBe("Weekly report");
  expect(screen.queryByTestId("new-schedule")).toBeNull();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/p/p1/schedules");
});

test("the wide window selects the first schedule and filters the list by name", async () => {
  const user = userEvent.setup();
  renderScreen(<SchedulesScreen project="p1" />, { client: client(), wide: true });
  expect((await screen.findByTestId("schedule-detail")).textContent).toContain("Nightly build");
  expect(screen.getByTestId("title").textContent).toBe("Schedules");
  await user.type(screen.getByLabelText("Search"), "WEEK");
  expect((await rows()).map((r) => within(r).getByText(/./, { selector: "b" }).textContent)).toEqual([
    "Weekly report",
  ]);
  expect(screen.getByTestId("schedule-detail").textContent).toContain("Weekly report");
});

test("a run's page shows its log; Run Again sends run_now and returns to the schedule", async () => {
  const user = userEvent.setup();
  const c = client().on("scheduleRuns", () => ({
    case: "scheduleHistory",
    value: {
      runs: [scheduleRun({ id: "r7", state: "failed", exitCode: 3, log: "step one\nboom", forMs: 1n })],
    },
  }));
  renderScreen(<SchedulesScreen project="p1" id="s1" run="r7" />, { client: c });
  const log = await screen.findByTestId("run-log");
  expect(log.textContent).toContain("Failed · exit 3");
  expect(log.querySelector("pre")?.textContent).toBe("step one\nboom");
  expect(screen.queryByTestId("schedule-detail")).toBeNull();
  await user.click(screen.getByRole("button", { name: "Run Again" }));
  expect(c.sentOf("scheduleAct")).toEqual([{ id: "s1", action: "run_now" }]);
  expect(location.pathname).toBe("/p/p1/schedules/s1");
});

test("New Schedule opens the sheet; saving closes it, reloads the list and opens the new schedule", async () => {
  const user = userEvent.setup();
  const c = client().on("scheduleSet", () => ({ case: "schedule", value: schedule({ id: "s9" }) }));
  renderScreen(<SchedulesScreen project="p1" />, { client: c, wide: true });
  await rows();
  await user.click(screen.getByTestId("new-schedule"));
  await user.type(screen.getByLabelText("Name"), "Fresh");
  await user.type(screen.getByLabelText("Script"), "ls");
  await user.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(screen.queryByTestId("new-schedule-sheet")).toBeNull());
  expect(location.pathname).toBe("/p/p1/schedules/s9");
  await waitFor(() => expect(c.sentOf("scheduleList")).toHaveLength(2));
});

test("a press of the Overview's plus opens the sheet, but a count found on opening does not", async () => {
  const c = client();
  const { Wrap } = wrapper({ client: c });
  const view = render(<SchedulesScreen project="p1" adding={2} />, { wrapper: Wrap });
  await rows();
  expect(screen.queryByTestId("new-schedule-sheet")).toBeNull();
  view.rerender(<SchedulesScreen project="p1" adding={3} />);
  expect(await screen.findByTestId("new-schedule-sheet")).toBeTruthy();
});

test("the list reloads when the project's schedules stream moves", async () => {
  const c = client();
  let seq = "4";
  c.core.cursors = () => [{ stream: "schedules:p1", sinceSeq: seq }];
  renderScreen(<SchedulesScreen project="p1" />, { client: c });
  await rows();
  seq = "5";
  c.emit("schedules:p1");
  await waitFor(() => expect(c.sentOf("scheduleList")).toHaveLength(2));
});
