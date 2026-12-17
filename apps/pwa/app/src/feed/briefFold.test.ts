import { expect, test } from "vitest";
import { folds } from "./briefFold.ts";

test("a short brief is whole", () => {
  expect(folds(54, 144)).toBe(false);
  expect(folds(144, 144)).toBe(false);
});

test("a brief a line or two over is whole", () => {
  expect(folds(192, 144)).toBe(false);
});

test("a long brief folds", () => {
  expect(folds(193, 144)).toBe(true);
  expect(folds(4000, 144)).toBe(true);
});

test("a brief not yet measured is whole", () => {
  expect(folds(0, 144)).toBe(false);
  expect(folds(500, 0)).toBe(false);
});
