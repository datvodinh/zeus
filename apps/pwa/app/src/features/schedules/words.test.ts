import { expect, test } from "vitest";
import { schedule, scheduleRun } from "../../test/controlKit.ts";
import { nextWords, result, resultLine } from "./words.ts";

test.each([
  [{ state: "succeeded" }, "Done"],
  [{ state: "running" }, "Running"],
  [{ state: "missed" }, "Missed"],
  [{ state: "canceled" }, "Stopped"],
  [{ state: "timed_out" }, "Took too long"],
  [{ state: "failed" }, "Failed"],
  [{ state: "failed", exitCode: 2 }, "Failed, exit 2"],
  [{ state: "succeeded", startedMs: 1000n, endedMs: 1400n }, "Done"],
  [{ state: "succeeded", startedMs: 1000n, endedMs: 43_000n }, "42 s"],
  [{ state: "succeeded", startedMs: 0n, endedMs: 60_000n }, "Done"],
  [{ state: "succeeded", startedMs: 1n, endedMs: 5_400_001n }, "1 h 30 min"],
  [{ state: "succeeded", startedMs: 5000n, endedMs: 4000n }, "Done"],
])("the run %o reads %s", (over, want) => {
  expect(result(scheduleRun(over))).toBe(want);
});

test("a run's own page says where it runs and how long it took", () => {
  expect(resultLine(scheduleRun({ state: "running", machineName: "Studio" }))).toBe("Running on Studio");
  expect(resultLine(scheduleRun({ startedMs: 1000n, endedMs: 43_000n }))).toBe("Done in 42 s");
  expect(resultLine(scheduleRun({ state: "failed", exitCode: 1 }))).toBe("Failed, exit 1");
});

test("the next run: its time, or why there is none", () => {
  const now = new Date(2026, 2, 10, 12).getTime();
  const next = BigInt(new Date(2026, 2, 11, 8).getTime());
  expect(nextWords(schedule({ nextRunMs: next }), now)).toBe("Tomorrow 8:00");
  expect(nextWords(schedule({ nextRunMs: 0n }), now)).toBe("Never");
  expect(nextWords(schedule({ nextRunMs: next, state: "paused" }), now)).toBe("Paused");
  expect(nextWords(schedule({ nextRunMs: next, state: "pending_approval" }), now)).toBe("Waits for you");
});
