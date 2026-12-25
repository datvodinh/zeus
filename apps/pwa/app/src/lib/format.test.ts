import { describe, expect, test } from "vitest";
import {
  age,
  clock,
  count,
  dayTime,
  doneAt,
  mark,
  midway,
  minutesLeft,
  nice,
  plainTime,
  readTime,
  took,
  when,
} from "./format.ts";

const at = (y: number, mo: number, d: number, h = 0, mi = 0) => new Date(y, mo - 1, d, h, mi).getTime();
const noon = at(2026, 3, 10, 12);
const own = (h: number, m: number) =>
  new Date(2000, 0, 1, h, m).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });

test("one of a thing is named alone, none and many with an s", () => {
  expect([0, 1, 2].map((n) => count(n, "file"))).toEqual(["0 files", "1 file", "2 files"]);
});

test("clock is empty for no time and a time of day otherwise", () => {
  expect(clock(0)).toBe("");
  expect(clock(at(2026, 3, 10, 9, 5))).toBe("9:05");
  expect(clock(at(2026, 3, 10, 21, 30))).toBe("21:30");
});

test("a device with a 12-hour clock gets its own words", () => {
  document.documentElement.toggleAttribute("data-halves", true);
  try {
    expect(clock(at(2026, 3, 10, 21, 30))).toBe(own(21, 30));
    expect(plainTime("00:05")).toBe(own(0, 5));
  } finally {
    document.documentElement.removeAttribute("data-halves");
  }
});

describe("age", () => {
  test.each([
    [0, "now"],
    [59, "now"],
    [60, "1 min"],
    [59 * 60, "59 min"],
    [60 * 60, "1 h"],
    [23 * 3600, "23 h"],
    [24 * 3600, "1 d"],
    [10 * 86400, "10 d"],
  ])("%d seconds ago reads %s", (seconds, want) => {
    expect(age(noon - seconds * 1000, noon)).toBe(want);
  });

  test("a time in the future reads now, never a negative age", () => {
    expect(age(noon + 5 * 3600 * 1000, noon)).toBe("now");
  });
});

describe("dayTime", () => {
  test("the next day is Tomorrow", () => {
    const ms = at(2026, 3, 11, 8, 0);
    expect(dayTime(ms, noon)).toBe(`Tomorrow ${clock(ms)}`);
  });
  test("the day before is Yesterday", () => {
    const ms = at(2026, 3, 9, 23, 0);
    expect(dayTime(ms, noon)).toBe(`Yesterday ${clock(ms)}`);
  });
  test("any other day is its date and time", () => {
    const ms = at(2026, 1, 2, 7, 0);
    const out = dayTime(ms, noon);
    expect(out.endsWith(` ${clock(ms)}`)).toBe(true);
    expect(out).toContain("2");
    expect(out).not.toMatch(/Today|Tomorrow|Yesterday|Tonight/);
  });
});

test("a finished thread says the time today, the day before that, and only Done without one", () => {
  expect(doneAt(at(2026, 3, 10, 9, 5), noon)).toBe("Done at 9:05");
  expect(doneAt(at(2026, 3, 9, 9, 5), noon)).toBe("Done yesterday");
  expect(doneAt(at(2026, 3, 6, 9, 5), noon)).toBe("Done Friday");
  expect(doneAt(at(2026, 1, 2, 9, 5), noon)).toBe("Done Jan 2");
  expect(doneAt(0, noon)).toBe("Done");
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
});

describe("mark", () => {
  test("yesterday says so, and an earlier day names the day", () => {
    const y = at(2026, 3, 9, 14, 20);
    expect(mark(y, noon)).toBe(`Yesterday ${clock(y)}`);
    const older = at(2026, 3, 2, 8, 0);
    expect(mark(older, noon)).toMatch(/2/);
    expect(mark(older, noon)).toContain(clock(older));
    expect(mark(older, noon)).not.toContain("Yesterday");
  });
});

test("a list says the time today, the weekday this week, else the date", () => {
  expect(when(at(2026, 3, 10, 9, 5), noon)).toBe("9:05");
  expect(when(at(2026, 3, 8, 9, 5), noon)).toBe("Sun");
  expect(when(at(2026, 1, 2, 9, 5), noon)).toBe("Jan 2");
  expect(when(0, noon)).toBe("");
});

test.each([
  [200, "1 s"],
  [42_000, "42 s"],
  [60_000, "1 min"],
  [3_600_000, "1 h"],
  [5_400_000, "1 h 30 min"],
])("%d ms took %s", (ms, want) => {
  expect(took(ms)).toBe(want);
});

test("a day in the middle of a sentence is a small word, a weekday stays as it is", () => {
  expect(midway("Tomorrow 8:00")).toBe("tomorrow 8:00");
  expect(midway("Friday 8:00")).toBe("Friday 8:00");
});

test("words from the broker get curly apostrophes, times no leading zero", () => {
  expect(nice("Don't allow")).toBe("Don’t allow");
  expect(plainTime("08:05")).toBe("8:05");
  expect(plainTime("18:05")).toBe("18:05");
});

test.each([
  ["8", "08:00"],
  ["8:05", "08:05"],
  ["805", "08:05"],
  ["8.30 pm", "20:30"],
  ["12 am", "00:00"],
  ["12pm", "12:00"],
  ["24:00", undefined],
  ["8:75", undefined],
  ["13 pm", undefined],
  ["soon", undefined],
])("the time typed as %j is %s", (text, want) => {
  expect(readTime(text)).toBe(want);
});
