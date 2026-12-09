import { expect, test } from "vitest";
import { filePage, type Place, page } from "./places.ts";

const pull: Place = {
  base: "/p/p1",
  stream: "chat:p1",
  target: { kind: "pull", project: "p1", repo: "acme/site", number: 7 },
};
const work: Place = { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } };

test("a pull request's page is under the chat or thread it was opened from", () => {
  expect(page(pull)).toBe("/p/p1/pr/acme/site/7");
  expect(page({ ...pull, base: "/t/t9" })).toBe("/t/t9/pr/acme/site/7");
});

test("a thread's work is its changes page", () => {
  expect(page(work)).toBe("/t/t1/changes");
});

test.each([
  ["src/main.ts", "/t/t1/changes/files/src%2Fmain.ts"],
  ["a b/c#d?.ts", "/t/t1/changes/files/a%20b%2Fc%23d%3F.ts"],
  ["", "/t/t1/changes/files/"],
])("the page of file %j keeps the whole path in one segment", (path, want) => {
  expect(filePage(work, path)).toBe(want);
});
