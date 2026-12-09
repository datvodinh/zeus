import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { at, schedule, scheduleRun } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { Detail } from "./ScheduleDetail.tsx";

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  vi.useRealTimers();
});

function show(s = schedule(), runs: ReturnType<typeof scheduleRun>[] = []) {
  const act = vi.fn(() => Promise.resolve());
  const client = renderScreen(<Detail s={s} project="p1" act={act} />, {
    client: new FakeClient().on("scheduleRuns", () => ({ case: "scheduleHistory", value: { runs } })),
  });
  return { act, client, user: userEvent.setup() };
}

const cell = (label: string) =>
  screen
    .getAllByText(label, { selector: ".mcell > span:first-child" })
    .map((l) => l.parentElement?.textContent.slice(label.length));

test("a script schedule shows its command, limits and what it may reach, with defaults spelled out", () => {
  show(schedule({ run: "make build --all", timeoutS: 1800, env: "staging", notify: "digest" }));
  expect(cell("Script")).toEqual(["make build --all"]);
  expect(cell("Timeout")).toEqual(["30 min"]);
  expect(cell("Runs on")).toEqual(["Any machine"]);
  expect(cell("Environment")).toEqual(["Staging"]);
  expect(cell("Secrets")).toEqual(["None"]);
  expect(cell("Network")).toEqual(["None"]);
  expect(cell("Commands")).toEqual(["make"]);
  expect(cell("Notify")).toEqual(["Digest"]);
});

test("an agent schedule shows its goal, its grants joined, and unknown words as they came", () => {
  show(
    schedule({
      kind: "agent",
      run: "",
      goal: "Sort the issues",
      machine: "Studio",
      env: "qa",
      notify: "weekly",
      secrets: ["NPM_TOKEN", "GH"],
      egress: ["npmjs.org"],
    }),
  );
  expect(cell("Goal")).toEqual(["Sort the issues"]);
  expect(cell("Runs on")).toEqual(["Studio"]);
  expect(cell("Environment")).toEqual(["qa"]);
  expect(cell("Secrets")).toEqual(["NPM_TOKEN, GH"]);
  expect(cell("Network")).toEqual(["npmjs.org"]);
  expect(cell("Commands")).toEqual(["Agent"]);
  expect(cell("Notify")).toEqual(["weekly"]);
});

test("listed commands replace the script's first word", () => {
  show(schedule({ commands: ["deploy", "status"] }));
  expect(cell("Commands")).toEqual(["deploy, status"]);
});

test.each([
  ["active", ["pause", "run-now"]],
  ["paused", ["resume", "run-now"]],
  ["pending_approval", []],
])("a schedule that is %s offers %j", (state, ids) => {
  show(schedule({ state }));
  for (const id of ["pause", "resume", "run-now"])
    expect(screen.queryByTestId(id) !== null, id).toBe(ids.includes(id));
});

test("Pause, Resume and Run Now act on the schedule; Run Now reloads its runs", async () => {
  const { act, client, user } = show(schedule({ id: "s4" }));
  await user.click(screen.getByTestId("pause"));
  expect(act).toHaveBeenLastCalledWith("s4", "pause");
  await user.click(screen.getByTestId("run-now"));
  expect(act).toHaveBeenLastCalledWith("s4", "run_now");
  await waitFor(() => expect(client.sentOf("scheduleRuns")).toEqual([{ id: "s4" }, { id: "s4" }]));
});

test("runs are listed newest first, at most twenty, each with its day and result", async () => {
  const runs = Array.from({ length: 22 }, (_, i) =>
    scheduleRun({
      id: `r${i}`,
      forMs: BigInt(at(2026, 3, 10, 0, i)),
      state: i === 21 ? "failed" : "succeeded",
    }),
  );
  show(schedule(), runs);
  const rows = await screen.findAllByTestId("run-row");
  expect(rows).toHaveLength(20);
  expect(rows[0]?.textContent).toBe("Today, 12:21 AMFailed · exit 0");
  expect(rows[19]?.textContent).toBe("Today, 12:02 AMSucceeded");
});

test("a schedule without runs shows no Runs group", async () => {
  const { client } = show();
  await waitFor(() => expect(client.sentOf("scheduleRuns")).toHaveLength(1));
  expect(screen.queryByTestId("runs")).toBeNull();
});

test("a script's run opens its log page even when it has a thread", async () => {
  const run = scheduleRun({ id: "r3", forMs: 1n, thread: "t8" });
  const first = show(schedule({ id: "s1", kind: "script" }), [run]);
  await first.user.click(await screen.findByTestId("run-row"));
  expect(location.pathname).toBe("/p/p1/schedules/s1/runs/r3");
});

test("an agent's run with a thread opens the thread, without one its log page", async () => {
  const { user } = show(schedule({ kind: "agent" }), [
    scheduleRun({ id: "r3", forMs: 2n, thread: "t8" }),
    scheduleRun({ id: "r4", forMs: 1n }),
  ]);
  const rows = await screen.findAllByTestId("run-row");
  await user.click(rows[0] as HTMLElement);
  expect(location.pathname).toBe("/t/t8");
  await user.click(rows[1] as HTMLElement);
  expect(location.pathname).toBe("/p/p1/schedules/s1/runs/r4");
});

test("Delete asks first: Cancel backs out, the named button deletes and returns to the list", async () => {
  const { act, user } = show(schedule({ id: "s4", name: "Nightly build" }));
  await user.click(screen.getByTestId("delete"));
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(act).not.toHaveBeenCalled();
  expect(screen.queryByTestId("delete-confirm")).toBeNull();
  await user.click(screen.getByTestId("delete"));
  const confirm = screen.getByTestId("delete-confirm");
  expect(confirm.textContent).toBe("Delete Nightly build");
  await user.click(confirm);
  expect(act).toHaveBeenCalledWith("s4", "delete");
  await waitFor(() => expect(location.pathname).toBe("/p/p1/schedules"));
  expect(within(screen.getByTestId("schedule-detail")).queryByTestId("delete")).toBeNull();
});
