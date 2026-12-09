import { expect, test } from "vitest";
import { backupTime, wordsOf } from "./backup.ts";
import { clock } from "./format.ts";

const at = (d: number, h: number, mi = 0) => new Date(2026, 2, d, h, mi).getTime();
const now = at(10, 12);

test("no backup time is empty", () => {
  expect(backupTime(0, now)).toBe("");
});

test("a backup made today shows only its time", () => {
  expect(backupTime(at(10, 3, 40), now)).toBe(clock(at(10, 3, 40)));
});

test("a backup made the day before says Yesterday and its time", () => {
  expect(backupTime(at(9, 15), now)).toBe(`Yesterday ${clock(at(9, 15))}`);
});

test("an older backup shows its day and no time", () => {
  const out = backupTime(at(2, 15), now);
  expect(out).toContain("2");
  expect(out).not.toContain("Yesterday");
  expect(out).not.toContain(clock(at(2, 15)));
});

test.each([
  ["", []],
  ["   \n\t ", []],
  ["apple", ["apple"]],
  ["  apple   banana\ncherry\t", ["apple", "banana", "cherry"]],
])("wordsOf(%j) splits on any whitespace and drops empties", (text, want) => {
  expect(wordsOf(text)).toEqual(want);
});
