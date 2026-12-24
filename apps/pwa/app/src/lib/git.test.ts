import { describe, expect, test } from "vitest";
import { pullVm } from "../test/vm.ts";
import { counts, namesIn, patchLines, pullKey, splitLines, splitPath } from "./git.ts";

test.each([
  [6, 3, "+6 −3"],
  [41, 0, "+41"],
  [0, 2, "−2"],
  [0, 0, ""],
])("%i added and %i removed lines read %j", (additions, deletions, want) => {
  expect(counts({ additions, deletions })).toBe(want);
});

test("pullKey is repo#number", () => {
  expect(pullKey({ repo: "acme/site", number: 7 })).toBe("acme/site#7");
});

test.each([
  ["src/app/main.ts", "main.ts", "src/app"],
  ["main.ts", "main.ts", ""],
  ["dir/", "", "dir"],
  ["", "", ""],
])("splitPath(%j) is name %j in dir %j", (path, name, dir) => {
  expect(splitPath(path)).toEqual({ name, dir });
});

describe("namesIn", () => {
  const pulls = [pullVm({ repo: "acme/site", number: 7 })];

  test("pr: and commit: links name a pull request and a commit, lower-casing the repository", () => {
    expect(namesIn("[x](pr:Acme/Site#12)", [])).toEqual([{ kind: "pull", repo: "acme/site", number: 12 }]);
    expect(namesIn("[x](commit:Acme/Site@abcdef1)", [])).toEqual([
      {
        kind: "commit",
        repo: "acme/site",
        sha: "abcdef1",
        url: "https://github.com/acme/site/commit/abcdef1",
      },
    ]);
  });

  test("a bare pull request address is a name only when the project knows that pull request", () => {
    expect(namesIn("https://github.com/Acme/Site/pull/7 done", pulls)).toEqual([
      { kind: "pull", repo: "acme/site", number: 7 },
      " done",
    ]);
    const unknown = "https://github.com/acme/site/pull/8 done";
    expect(namesIn(unknown, pulls)).toEqual([unknown]);
  });

  test("a bare github.com commit address is a commit; another host's is left as text", () => {
    const url = "https://github.com/acme/site/commit/0123456789abcdef";
    expect(namesIn(url, [])).toEqual([{ kind: "commit", repo: "acme/site", sha: "0123456789abcdef", url }]);
    const other = "https://gitlab.example/acme/site/commit/0123456";
    expect(namesIn(other, [])).toEqual([other]);
  });

  test.each([
    "[label](https://example.com/page)",
    "[label](thread:has space)",
    "[label](thread:)",
    "[label](pr:acme/site#x)",
    "[label](commit:acme/site@xyz)",
    "[label](commit:acme/site@abc)",
    "[unterminated](thread:t1",
    "](thread:t1)",
  ])("%j is not a name and stays text", (text) => {
    expect(namesIn(text, pulls)).toEqual([text]);
  });

  test("several names in one message keep their order and the text between them", () => {
    expect(namesIn("[a](thread:t1) and [b](thread:t2)", [])).toEqual([
      { kind: "thread", id: "t1", label: "a" },
      " and ",
      { kind: "thread", id: "t2", label: "b" },
    ]);
  });

  test("a very long message without names comes back whole", () => {
    const long = "[(".repeat(500);
    expect(namesIn(long, pulls)).toEqual([long]);
  });
});

describe("patchLines", () => {
  test("lines that are not part of a hunk, such as the no-newline marker, are dropped", () => {
    const lines = patchLines("@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b");
    expect(lines.map((l) => l.kind)).toEqual(["hunk", "del", "add"]);
  });
});

describe("splitLines", () => {
  test("pairs removed lines with added ones and leaves the longer side alone", () => {
    const lines = patchLines("@@ -1 +1 @@\n keep\n-a\n-b\n+A\n end");
    const pairs = splitLines(lines);
    expect(pairs).toHaveLength(5);
    expect(pairs[0]?.hunk?.kind).toBe("hunk");
    expect(pairs[1]?.left).toBe(pairs[1]?.right);
    expect([pairs[2]?.left?.text, pairs[2]?.right?.text]).toEqual(["a", "A"]);
    expect([pairs[3]?.left?.text, pairs[3]?.right]).toEqual(["b", undefined]);
    expect(pairs[4]?.left?.text).toBe("end");
  });
});
