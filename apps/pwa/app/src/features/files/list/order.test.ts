import { expect, test } from "vitest";
import { dir, file } from "../../../test/files.ts";
import { daysLeft, ordered } from "./order.ts";

const day = 86_400_000;

test("folders, then files newest first, each conflict copy under its original", () => {
  const list = [
    file("a/old.md", { modifiedMs: 1n }),
    file("a/totals 2.md", { modifiedMs: 5n, conflictOf: "a/totals.md" }),
    file("a/totals.md", { modifiedMs: 3n }),
    file("a/lost 2.md", { modifiedMs: 2n, conflictOf: "a/lost.md" }),
    dir("a/sub"),
  ];
  expect(ordered(list).map((e) => e.path)).toEqual([
    "a/sub",
    "a/totals.md",
    "a/totals 2.md",
    "a/lost 2.md",
    "a/old.md",
  ]);
});

test("days left count down from 30 and never below 1", () => {
  expect(daysLeft(0, 0)).toBe(30);
  expect(daysLeft(0, 10 * day + 5)).toBe(20);
  expect(daysLeft(0, 40 * day)).toBe(1);
});
