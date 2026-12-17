import { expect, test } from "vitest";
import { filePage, type Place } from "./places.ts";

const work: Place = { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } };

test.each([
  ["src/main.ts", "/t/t1/changes/files/src%2Fmain.ts"],
  ["a b/c#d?.ts", "/t/t1/changes/files/a%20b%2Fc%23d%3F.ts"],
  ["", "/t/t1/changes/files/"],
])("the page of file %j keeps the whole path in one segment", (path, want) => {
  expect(filePage(work, path)).toBe(want);
});
