import { expect, test } from "vitest";
import { shownZone, utc, zoneToTake } from "./zone.ts";

test.each([
  ["", "Asia/Tokyo", "Asia/Tokyo"],
  ["UTC", "Asia/Tokyo", "Asia/Tokyo"],
  ["Europe/Paris", "Asia/Tokyo", undefined],
  [utc, "Asia/Tokyo", undefined],
  ["UTC", "UTC", undefined],
  ["UTC", "Etc/UTC", undefined],
])("an account on %o opened in %s takes %o", (account, here, want) => {
  expect(zoneToTake(account, here)).toBe(want);
});

test("UTC is a choice of its own, so an account that never chose shows it without having it", () => {
  expect(shownZone("UTC")).toBe(utc);
  expect(shownZone("")).toBe(utc);
  expect(shownZone("Asia/Tokyo")).toBe("Asia/Tokyo");
});
