import { expect, test } from "vitest";
import { dir, file } from "../../test/files.ts";
import { daysLeft, ordered, recent } from "./order.ts";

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

test("the four newest files, without folders or what only the app writes", () => {
  const list = [
    file("outputs/a.md", { modifiedMs: 3n }),
    file("memory/rules.md", { modifiedMs: 9n }),
    file("b.md", { modifiedMs: 7n }),
    dir("outputs", 1, { modifiedMs: 8n }),
    file("uploads/c.png", { modifiedMs: 5n }),
    file("d.md", { modifiedMs: 1n }),
    file("e.md", { modifiedMs: 2n }),
  ];
  expect(recent(list).map((e) => e.path)).toEqual(["b.md", "uploads/c.png", "outputs/a.md", "e.md"]);
});

test("days left count down from 30 and never below 1", () => {
  expect(daysLeft(0, 0)).toBe(30);
  expect(daysLeft(0, 10 * day + 5)).toBe(20);
  expect(daysLeft(0, 40 * day)).toBe(1);
});
