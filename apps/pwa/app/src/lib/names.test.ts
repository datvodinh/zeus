import { expect, test } from "vitest";
import { systemName } from "./names.ts";

test.each([
  ["darwin", "macOS"],
  ["macos", "macOS"],
  ["linux", "Linux"],
  ["windows", "Windows"],
  ["freebsd", "freebsd"],
  ["", ""],
])("systemName(%j) is %j", (os, want) => {
  expect(systemName(os)).toBe(want);
});
