import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { at, schedule, scheduleRun } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { RunDetail } from "./RunDetail.tsx";

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(at(2026, 3, 10, 12));
});

afterEach(() => {
  vi.useRealTimers();
});

function show(runs: ReturnType<typeof scheduleRun>[], runId = "r1") {
  const onRunAgain = vi.fn();
  const client = renderScreen(
    <RunDetail s={schedule({ id: "s1" })} runId={runId} project="p1" onRunAgain={onRunAgain} />,
    { client: new FakeClient().on("scheduleRuns", () => ({ case: "scheduleHistory", value: { runs } })) },
  );
  return { client, onRunAgain, user: userEvent.setup() };
}

test("shows the run's time, result and log lines", async () => {
  show([
    scheduleRun({
      id: "r1",
      forMs: BigInt(at(2026, 3, 10, 8)),
      startedMs: 1000n,
      endedMs: 31_000n,
      log: "one\ntwo",
    }),
  ]);
  const log = await screen.findByTestId("run-log");
  expect(log.querySelector("b")?.textContent).toBe("Today, 8:00 AM");
  expect(log.querySelector("small")?.textContent).toBe("Succeeded · 30s");
  expect(log.querySelector("pre")?.textContent).toBe("one\ntwo");
});

test("a run that was never due is dated by when it started, and an empty log stays empty", async () => {
  show([scheduleRun({ id: "r1", startedMs: BigInt(at(2026, 3, 9, 7, 5)), state: "running" })]);
  const log = await screen.findByTestId("run-log");
  expect(log.querySelector("b")?.textContent).toBe("Yesterday, 7:05 AM");
  expect(log.querySelector("pre")?.textContent).toBe("");
});

test("a run the history does not hold shows nothing", async () => {
  const { client } = show([scheduleRun({ id: "other" })], "r1");
  await waitFor(() => expect(client.sentOf("scheduleRuns")).toEqual([{ id: "s1" }]));
  expect(screen.queryByTestId("run-log")).toBeNull();
  expect(screen.queryByRole("button")).toBeNull();
});

test("Run Again runs the schedule and goes back to it; Back only goes back", async () => {
  const { onRunAgain, user } = show([scheduleRun({ id: "r1" })]);
  await screen.findByTestId("run-log");
  history.replaceState(null, "", "/p/p1/schedules/s1/runs/r1");
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/p/p1/schedules/s1");
  expect(onRunAgain).not.toHaveBeenCalled();
  history.replaceState(null, "", "/p/p1/schedules/s1/runs/r1");
  await user.click(screen.getByRole("button", { name: "Run Again" }));
  expect(onRunAgain).toHaveBeenCalledTimes(1);
  expect(location.pathname).toBe("/p/p1/schedules/s1");
});
