import { describe, expect, test } from "vitest";
import { schedule, scheduleRun } from "../../test/controlKit.ts";
import { lastWord, notifyWord, runResult } from "./words.ts";

describe("runResult", () => {
  test.each([
    ["succeeded", "Succeeded"],
    ["running", "Running"],
    ["missed", "Missed"],
    ["skipped", "Skipped"],
    ["canceled", "Canceled"],
  ])("names the state %s as %s when the run has no duration", (state, word) => {
    expect(runResult(scheduleRun({ state }))).toBe(word);
  });

  test("a failed run shows its exit code instead of its duration", () => {
    expect(runResult(scheduleRun({ state: "failed", exitCode: 2, startedMs: 1000n, endedMs: 9000n }))).toBe(
      "Failed · exit 2",
    );
  });

  test("a timed-out run shows its exit code", () => {
    expect(runResult(scheduleRun({ state: "timed_out", exitCode: 124 }))).toBe("Timed out · exit 124");
  });

  test.each([
    [1000n, 1400n, "Succeeded · 0s"],
    [1000n, 43_000n, "Succeeded · 42s"],
    [1000n, 60_400n, "Succeeded · 59s"],
    [0n, 60_000n, "Succeeded · 1 min"],
    [0n, 600_000n, "Succeeded · 10 min"],
  ])("a finished run from %d to %d reads %s", (startedMs, endedMs, want) => {
    expect(runResult(scheduleRun({ startedMs, endedMs }))).toBe(want);
  });

  test("a run that has not ended, or ended before it started, shows no duration", () => {
    expect(runResult(scheduleRun({ startedMs: 5000n }))).toBe("Succeeded");
    expect(runResult(scheduleRun({ startedMs: 5000n, endedMs: 4000n }))).toBe("Succeeded");
  });

  test("an unknown state is shown as it came", () => {
    expect(runResult(scheduleRun({ state: "queued" }))).toBe("queued");
  });
});

describe("lastWord", () => {
  test("a paused schedule says Paused whatever its last run was", () => {
    expect(lastWord(schedule({ state: "paused", lastState: "failed" }))).toBe("Paused");
  });

  test("a schedule that waits for approval says so", () => {
    expect(lastWord(schedule({ state: "pending_approval", lastState: "succeeded" }))).toBe(
      "Waiting for approval",
    );
  });

  test.each([
    ["succeeded", "Succeeded"],
    ["failed", "Failed"],
    ["running", "Running"],
    ["missed", "Missed"],
    ["", ""],
    ["skipped", ""],
  ])("an active schedule whose last run was %j reads %j", (lastState, want) => {
    expect(lastWord(schedule({ lastState }))).toBe(want);
  });
});

test("notifyWord names every notify setting the sheet offers", () => {
  expect(notifyWord).toEqual({
    always: "Always",
    on_failure: "On failure",
    never: "Never",
    digest: "Digest",
  });
});
