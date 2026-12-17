import { expect, test } from "vitest";
import { showsRemoved } from "./useDeleted.ts";

const known = (t: string) => t === "t_other";

test("a page belongs to a deleted project when it is its chat or Overview, or a thread the core let go of", () => {
  expect(showsRemoved("/p/p1", "p1", known)).toBe(true);
  expect(showsRemoved("/p/p1/threads", "p1", known)).toBe(true);
  expect(showsRemoved("/p/p10", "p1", known)).toBe(false);
  expect(showsRemoved("/t/t_gone", "p1", known)).toBe(true);
  expect(showsRemoved("/t/t_other", "p1", known)).toBe(false);
  expect(showsRemoved("/inbox", "p1", known)).toBe(false);
});
