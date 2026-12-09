import { expect, test } from "vitest";
import { harnessName, hostHarnesses, listedHarnesses, pickHarnesses, systemName } from "./names.ts";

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

test("every agent that can be picked or can host has a display name", () => {
  for (const h of [...pickHarnesses, ...hostHarnesses]) expect(harnessName[h], h).toBeTruthy();
});

test("every agent that can be picked lists its models, and hosts are among the pickable", () => {
  for (const h of pickHarnesses) expect(listedHarnesses.has(h), h).toBe(true);
  for (const h of hostHarnesses) expect(pickHarnesses, h).toContain(h);
});
