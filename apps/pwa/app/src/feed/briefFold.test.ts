import { expect, test } from "vitest";
import { briefFolds } from "./briefFold.ts";

test("a short brief is whole", () => {
  expect(briefFolds(54, 144)).toBe(false);
  expect(briefFolds(144, 144)).toBe(false);
});

test("a brief a line or two over is whole", () => {
  expect(briefFolds(192, 144)).toBe(false);
});

test("a long brief folds", () => {
  expect(briefFolds(193, 144)).toBe(true);
  expect(briefFolds(4000, 144)).toBe(true);
});

test("a brief not yet measured is whole", () => {
  expect(briefFolds(0, 144)).toBe(false);
  expect(briefFolds(500, 0)).toBe(false);
});
