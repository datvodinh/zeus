import { expect, test } from "vitest";
import { gitRoute } from "./gitRoute.ts";

const pullInChat = { kind: "pull", project: "p1", repo: "acme/site", number: 7 };
const pullInThread = { kind: "pull", project: "", repo: "acme/site", number: 7 };

test.each([
  [
    "/p/p1/pr/acme/site/7",
    { base: "/p/p1", stream: "chat:p1", target: pullInChat },
    "p1",
    "",
    false,
    undefined,
  ],
  [
    "/p/p1/pr/acme/site/7/files",
    { base: "/p/p1", stream: "chat:p1", target: pullInChat },
    "p1",
    "",
    true,
    undefined,
  ],
  [
    "/p/p1/pr/acme/site/7/files/src%2Fmain.ts",
    { base: "/p/p1", stream: "chat:p1", target: pullInChat },
    "p1",
    "",
    true,
    "src/main.ts",
  ],
  [
    "/t/t1/pr/acme/site/7",
    { base: "/t/t1", stream: "thread:t1", target: pullInThread },
    "",
    "t1",
    false,
    undefined,
  ],
  [
    "/t/t1/pr/acme/site/7/files/a%20b.ts",
    { base: "/t/t1", stream: "thread:t1", target: pullInThread },
    "",
    "t1",
    true,
    "a b.ts",
  ],
  [
    "/t/t1/changes",
    { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } },
    "",
    "t1",
    false,
    undefined,
  ],
  [
    "/t/t1/changes/files",
    { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } },
    "",
    "t1",
    true,
    undefined,
  ],
  [
    "/t/t1/changes/files/README.md",
    { base: "/t/t1", stream: "thread:t1", target: { kind: "work", thread: "t1" } },
    "",
    "t1",
    true,
    "README.md",
  ],
])("%s is a change opened from its chat or thread", (path, place, project, thread, files, file) => {
  expect(gitRoute(path)).toEqual({ place, project, thread, files, path: file });
});

test("the repository in an address is read in lower case", () => {
  expect(gitRoute("/p/p1/pr/Acme/Site/7")?.place.target).toMatchObject({ repo: "acme/site" });
});

test.each([
  "/",
  "/p/p1",
  "/p/p1/pr/acme/site",
  "/p/p1/pr/acme/site/7/extra",
  "/p/p1/pr/acme/site/7/files/a/b",
  "/t/t1",
  "/t/t1/changes/extra",
  "/p/p1/changes",
  "/x/t1/changes",
])("%s is not a change", (path) => {
  expect(gitRoute(path)).toBeNull();
});

test("a pull request number that is not a number is still read, as NaN, without a crash", () => {
  const r = gitRoute("/p/p1/pr/acme/site/seven");
  expect(r?.place.target).toMatchObject({ kind: "pull", repo: "acme/site" });
  expect(Number.isNaN((r?.place.target as { number: number } | undefined)?.number)).toBe(true);
});
