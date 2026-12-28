import { expect, test } from "vitest";
import { zoneToTake } from "./zone.ts";

test.each([
  ["", null, "Asia/Tokyo", "Asia/Tokyo"],
  ["UTC", "Asia/Tokyo", "Asia/Tokyo", "Asia/Tokyo"],
  ["Europe/Paris", null, "Asia/Tokyo", "Asia/Tokyo"],
  ["Europe/Paris", "Europe/Paris", "Asia/Tokyo", "Asia/Tokyo"],
  ["Europe/Paris", "Asia/Tokyo", "Asia/Tokyo", undefined],
  ["Asia/Tokyo", null, "Asia/Tokyo", undefined],
  ["UTC", null, "UTC", undefined],
  ["Europe/Paris", null, "Etc/UTC", undefined],
])("an account on %o, last given %o by a device now in %s, takes %o", (account, taken, here, want) => {
  expect(zoneToTake(account, taken, here)).toBe(want);
});
