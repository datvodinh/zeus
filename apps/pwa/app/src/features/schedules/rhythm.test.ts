import * as fc from "fast-check";
import { expect, test } from "vitest";
import { schedule } from "../../test/controlKit.ts";
import { days, everies, type Rhythm, repeatWords, rhythmOf, spanWords, timesOf } from "./rhythm.ts";

const two = (n: number) => String(n).padStart(2, "0");
const of = (cron: string) => rhythmOf(schedule({ cron }));

test.each([
  ["5 * * * *", { repeat: "hourly", time: "00:05" }],
  ["0 8 * * *", { repeat: "daily", time: "08:00" }],
  ["45 17 * * 1-5", { repeat: "weekdays", time: "17:45" }],
  ["0 9 * * 5", { repeat: "weekly", time: "09:00", day: "5" }],
  ["0 9 * * 7", { repeat: "weekly", day: "0" }],
  ["*/5 * * * *", { repeat: "cron", cron: "*/5 * * * *" }],
  ["0 9 1 * *", { repeat: "cron" }],
  ["0 9 * * 1,3", { repeat: "cron" }],
  ["0 0 9 * * *", { repeat: "cron" }],
])("the cron line %s is %j", (cron, want) => {
  expect(of(cron)).toMatchObject(want);
});

test("what you pick is what a schedule reads back", () => {
  const time = fc
    .tuple(fc.integer({ min: 0, max: 23 }), fc.integer({ min: 0, max: 59 }))
    .map(([h, m]) => `${two(h)}:${two(m)}`);
  const picked: fc.Arbitrary<Rhythm> = fc.record({
    repeat: fc.constantFrom("daily" as const, "weekdays" as const, "weekly" as const, "every" as const),
    time,
    day: fc.constantFrom(...days.map((_, i) => String(i))),
    every: fc.constantFrom(...everies),
    cron: fc.constant("0 8 * * *"),
  });
  fc.assert(
    fc.property(picked, (r) => {
      const back = rhythmOf(schedule({ ...timesOf(r) }));
      expect(back.repeat).toBe(r.repeat);
      if (r.repeat === "every") expect(back.every).toBe(r.every);
      else expect(back.time).toBe(r.time);
      if (r.repeat === "weekly") expect(back.day).toBe(r.day);
    }),
  );
});

test("a schedule for one moment is once, and has no rhythm to save over it", () => {
  expect(rhythmOf(schedule({ atMs: 5n })).repeat).toBe("once");
});

test.each([
  ["1h", "hour"],
  ["2h", "2 hours"],
  ["15m", "15 min"],
  ["1h30m", "1 hour 30 min"],
  ["2h5m", "2 hours 5 min"],
  ["later", "later"],
])("every %s reads %s", (every, want) => {
  expect(spanWords(every)).toBe(want);
});

test.each([
  [{ cron: "0 * * * *" }, "Every hour"],
  [{ cron: "0 9 * * 5" }, "Every Friday"],
  [{ cron: "", every: "30m" }, "Every 30 min"],
  [{ cron: "0 9 1 * *", label: "The first of each month" }, "The first of each month"],
  [{ cron: "0 9 1 * *", label: "" }, "0 9 1 * *"],
])("the schedule %j says %s", (over, want) => {
  expect(repeatWords(schedule(over))).toBe(want);
});
