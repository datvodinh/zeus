import { afterEach, expect, test } from "vitest";
import { closePip, floatPip, floatsOnLeave, nearestCorner, pipNow, settlePip } from "./pip.ts";

afterEach(() => {
  closePip();
  settlePip("tr");
});

test("float, then close only by its own thread or by none", () => {
  floatPip("t1");
  expect(pipNow().thread).toBe("t1");
  closePip("t2");
  expect(pipNow().thread).toBe("t1");
  closePip("t1");
  expect(pipNow().thread).toBe("");
});

test.each([
  [10, 10, "tl"],
  [990, 10, "tr"],
  [10, 790, "bl"],
  [990, 790, "br"],
  [500, 400, "br"],
])("a tile let go at %i,%i settles %s", (x, y, want) => {
  expect(nearestCorner(x, y, 1000, 800)).toBe(want);
});

test.each([
  [true, true, "working", true],
  [false, true, "working", false],
  [true, false, "working", false],
  [true, true, "done", false],
  [true, true, "needs_you", false],
])("open %j, screen %j, %s: floats %j", (open, screen, state, want) => {
  expect(floatsOnLeave(open, screen, state)).toBe(want);
});
