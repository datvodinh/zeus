import { expect, test } from "vitest";
import { planCount } from "./planCount.ts";

test("the capsule counts the step in hand", () => {
  expect(planCount(["done", "now", "todo", "todo"], false, 0, 0)).toBe("2/4");
  expect(planCount(["todo", "todo"], false, 0, 0)).toBe("0/2");
  expect(planCount(["done", "done"], false, 0, 0)).toBe("2/2");
});

test("at rest it counts what was ticked off, not the step left in hand", () => {
  expect(planCount(["now", "todo", "todo", "todo"], true, 1, 4)).toBe("0/4");
  expect(planCount(["done", "done", "now"], true, 3, 3)).toBe("2/3");
});

test("before the steps load it is the thread's own count, and nothing with no plan", () => {
  expect(planCount([], false, 2, 5)).toBe("2/5");
  expect(planCount([], false, 0, 0)).toBe("");
});
