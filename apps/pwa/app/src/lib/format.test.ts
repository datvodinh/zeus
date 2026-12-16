import { describe, expect, test } from "vitest";
import { age, clock, dayTime, initials, mark, minutesLeft } from "./format.ts";

const at = (y: number, mo: number, d: number, h = 0, mi = 0) => new Date(y, mo - 1, d, h, mi).getTime();
const noon = at(2026, 3, 10, 12);

test("clock is empty for no time and a time of day otherwise", () => {
  expect(clock(0)).toBe("");
  expect(clock(at(2026, 3, 10, 9, 5))).toMatch(/9.05/);
});

describe("age", () => {
  test.each([
    [0, "now"],
    [59, "now"],
    [60, "1m"],
    [59 * 60, "59m"],
    [60 * 60, "1h"],
    [23 * 3600, "23h"],
    [24 * 3600, "1d"],
    [10 * 86400, "10d"],
  ])("%d seconds ago reads %s", (seconds, want) => {
    expect(age(noon - seconds * 1000, noon)).toBe(want);
  });

  test("a time in the future reads now, never a negative age", () => {
    expect(age(noon + 5 * 3600 * 1000, noon)).toBe("now");
  });
});

describe("dayTime", () => {
  test("no time is empty", () => {
    expect(dayTime(0, noon)).toBe("");
  });
  test("the same day before 18:00 is Today", () => {
    const ms = at(2026, 3, 10, 9, 30);
    expect(dayTime(ms, noon)).toBe(`Today, ${clock(ms)}`);
  });
  test("the same day from 18:00 is Tonight", () => {
    const ms = at(2026, 3, 10, 18, 0);
    expect(dayTime(ms, noon)).toBe(`Tonight ${clock(ms)}`);
  });
  test("the next day is Tomorrow", () => {
    const ms = at(2026, 3, 11, 8, 0);
    expect(dayTime(ms, noon)).toBe(`Tomorrow ${clock(ms)}`);
  });
  test("the day before is Yesterday", () => {
    const ms = at(2026, 3, 9, 23, 0);
    expect(dayTime(ms, noon)).toBe(`Yesterday, ${clock(ms)}`);
  });
  test("any other day is its date and time", () => {
    const ms = at(2026, 1, 2, 7, 0);
    const out = dayTime(ms, noon);
    expect(out.endsWith(`, ${clock(ms)}`)).toBe(true);
    expect(out).toContain("2");
    expect(out).not.toMatch(/Today|Tomorrow|Yesterday|Tonight/);
  });
});

describe("minutesLeft", () => {
  test.each([
    [0, "0 min left"],
    [1, "1 min left"],
    [59, "59 min left"],
    [60, "1 h left"],
    [150, "3 h left"],
  ])("%d minutes ahead reads %s", (minutes, want) => {
    expect(minutesLeft(noon + minutes * 60000, noon)).toBe(want);
  });

  test("a time already past has 0 min left", () => {
    expect(minutesLeft(noon - 3600000, noon)).toBe("0 min left");
  });
});

describe("initials", () => {
  test.each([
    ["Ada Lovelace", "AL"],
    ["  ada   lovelace  king ", "AL"],
    ["ada", "AD"],
    ["a", "A"],
    ["", ""],
    ["   ", ""],
  ])("%j gives %j", (name, want) => {
    expect(initials(name)).toBe(want);
  });
});

describe("mark", () => {
  test("no time is no mark", () => {
    expect(mark(0, noon)).toBe("");
  });

  test("today is the clock time alone", () => {
    expect(mark(at(2026, 3, 10, 9, 5), noon)).toBe(clock(at(2026, 3, 10, 9, 5)));
  });

  test("yesterday says so, and an earlier day names the day", () => {
    const y = at(2026, 3, 9, 14, 20);
    expect(mark(y, noon)).toBe(`Yesterday ${clock(y)}`);
    const older = at(2026, 3, 2, 8, 0);
    expect(mark(older, noon)).toMatch(/2/);
    expect(mark(older, noon)).toContain(clock(older));
    expect(mark(older, noon)).not.toContain("Yesterday");
  });
});
