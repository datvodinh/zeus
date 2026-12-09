import { expect, test } from "vitest";
import { cx } from "./cx.ts";

test.each([
  [["a", "b"], "a b"],
  [["a", false, null, undefined, "", "b"], "a b"],
  [[false, undefined], ""],
  [[], ""],
  [["a b", "c"], "a b c"],
] as const)("cx(%j) joins the names that are set into %j", (parts, want) => {
  expect(cx(...parts)).toBe(want);
});
