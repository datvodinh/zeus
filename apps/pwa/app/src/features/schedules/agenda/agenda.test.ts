import { expect, test } from "vitest";
import { at, schedule, scheduleRun } from "../../../test/controlKit.ts";
import { agendaOf } from "./day.ts";
import { marksOf } from "./track.ts";

const ms = (day: number, hour: number, minute = 0) => BigInt(at(2026, 3, day, hour, minute));
const now = at(2026, 3, 10, 12);
const run = (over: Parameters<typeof scheduleRun>[0]) => scheduleRun(over);

test("what is due stands today by time, then under each day, once a day per schedule", () => {
  const { next, later } = agendaOf(
    [
      schedule({ id: "a", name: "Build", upcomingMs: [ms(10, 15), ms(10, 16), ms(11, 9)] }),
      schedule({ id: "b", name: "Report", nextRunMs: ms(10, 13, 30), upcomingMs: [ms(12, 9), ms(20, 9)] }),
      schedule({ id: "c", name: "Off", state: "paused", nextRunMs: ms(10, 14) }),
    ],
    now,
  );
  expect(next.map((x) => [x.s.id, x.ms])).toEqual([
    ["b", Number(ms(10, 13, 30))],
    ["a", Number(ms(10, 15))],
  ]);
  expect(later.map((d) => [d.head, d.slots.map((x) => x.s.id)])).toEqual([
    ["Tomorrow", ["a"]],
    ["Thursday", ["b"]],
    ["Friday, March 20", ["b"]],
  ]);
});

test.each([
  ["a run that goes on", [{ id: "r", state: "running", startedMs: ms(8, 9) }], "r"],
  ["one that waits for a machine", [{ id: "r", state: "queued", forMs: ms(10, 11) }], "r"],
  [
    "today's last run",
    [
      { id: "r2", forMs: ms(10, 9) },
      { id: "r1", forMs: ms(10, 7) },
    ],
    "r2",
  ],
  ["last night's failure while it is the latest", [{ id: "r", state: "failed", forMs: ms(9, 22) }], "r"],
  [
    "not a failure a later run made good",
    [
      { id: "r2", state: "running", startedMs: ms(10, 11) },
      { id: "r1", state: "failed", forMs: ms(9, 22) },
    ],
    "r2",
  ],
  ["not yesterday's success", [{ id: "r", forMs: ms(9, 22) }], undefined],
  ["not a failure from two days ago", [{ id: "r", state: "failed", forMs: ms(8, 9) }], undefined],
])("the day shows %s", (_, recent, want) => {
  const { past } = agendaOf([schedule({ recent: recent.map(run) })], now);
  expect(past[0]?.run?.id).toBe(want);
});

test("a schedule that waits for your answer has not started", () => {
  const { waits, next } = agendaOf([schedule({ state: "pending_approval", nextRunMs: ms(10, 15) })], now);
  expect([waits.length, next.length]).toEqual([1, 0]);
});

test("the day's track marks what ran, what comes next and what follows", () => {
  const s = schedule({
    cron: "0 9 * * *",
    recent: [
      run({ id: "b", state: "failed", forMs: ms(10, 6) }),
      run({ id: "a", forMs: ms(10, 0) }),
      run({ id: "z", forMs: ms(9, 6) }),
    ],
    upcomingMs: [ms(10, 18), ms(11, 18)],
  });
  expect(marksOf(s, now)).toEqual([
    { at: 0.25, kind: "bad" },
    { at: 0, kind: "done" },
    { at: 0.75, kind: "next" },
  ]);
  expect(marksOf({ ...s, state: "paused" }, now)).toHaveLength(2);
});

test("a steady schedule goes on to midnight past the times the broker names", () => {
  const s = schedule({ cron: "", every: "2h", upcomingMs: [ms(10, 14), ms(10, 16)] });
  expect(marksOf(s, now).map((m) => m.at * 24)).toEqual([14, 16, 18, 20, 22]);
});
