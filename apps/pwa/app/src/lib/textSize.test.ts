import { afterEach, expect, test } from "vitest";
import { defaultStep, rootZoom, setTextSize, stepOf, textSizes } from "./textSize.ts";

afterEach(() => setTextSize(defaultStep));

test("five steps, the iPhone's sizes over its default, which is the second", () => {
  expect(textSizes).toEqual([0.89, 1, 1.1, 1.21, 1.47]);
  expect(textSizes[defaultStep]).toBe(1);
});

test.each([
  [null, 1],
  ["0", 0],
  ["4", 4],
  ["5", 1],
  ["-1", 1],
  ["2.5", 1],
  ["big", 1],
])("a stored %j reads as step %i", (v, want) => {
  expect(stepOf(v)).toBe(want);
});

test("a step zooms the root at once and is kept on this device; the default leaves no zoom", () => {
  setTextSize(3);
  expect(document.documentElement.style.zoom).toBe("1.21");
  expect(localStorage.getItem("textSize")).toBe("3");
  expect(rootZoom()).toBe(1.21);
  setTextSize(1);
  expect(document.documentElement.style.zoom).toBe("");
  expect(rootZoom()).toBe(1);
});
