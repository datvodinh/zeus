import { describe, expect, test } from "vitest";
import { pullVm } from "../test/vm.ts";
import { counts, files, namesIn, patchLines, pullKey, splitLines, splitPath } from "./git.ts";

test("counts is empty for a change without lines and +a −d otherwise", () => {
  expect(counts({ additions: 0, deletions: 0 })).toBe("");
  expect(counts({ additions: 3, deletions: 0 })).toBe("+3 −0");
  expect(counts({ additions: 0, deletions: 2 })).toBe("+0 −2");
});

test("files says file for one and files otherwise", () => {
  expect(files(1)).toBe("1 file");
  expect(files(0)).toBe("0 files");
  expect(files(12)).toBe("12 files");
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

  test("plain text stays one piece and empty text gives nothing", () => {
    expect(namesIn("nothing to see", pulls)).toEqual(["nothing to see"]);
    expect(namesIn("", pulls)).toEqual([]);
  });

  test("a thread link becomes the thread with its label, with the text around it kept", () => {
    expect(namesIn("See [the fix](thread:t_1-a) now", pulls)).toEqual([
      "See ",
      { kind: "thread", id: "t_1-a", label: "the fix" },
      " now",
    ]);
  });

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
  test("an empty patch has no lines", () => {
    expect(patchLines("")).toEqual([]);
  });

  test("numbers old and new lines from the hunk header", () => {
    const lines = patchLines("@@ -10,3 +20,4 @@ fn main()\n same\n-gone\n+new1\n+new2\n tail");
    expect(lines).toEqual([
      { kind: "hunk", old: 0, new: 0, text: "fn main()" },
      { kind: "same", old: 10, new: 20, text: "same" },
      { kind: "del", old: 11, new: 0, text: "gone" },
      { kind: "add", old: 0, new: 21, text: "new1" },
      { kind: "add", old: 0, new: 22, text: "new2" },
      { kind: "same", old: 12, new: 23, text: "tail" },
    ]);
  });

  test("a hunk header without a section names its start lines, and counts may be left out", () => {
    expect(patchLines("@@ -1 +1 @@")).toEqual([{ kind: "hunk", old: 0, new: 0, text: "−1 +1" }]);
  });

  test("a second hunk restarts the numbering", () => {
    const lines = patchLines("@@ -1,1 +1,1 @@\n a\n@@ -50,1 +60,1 @@\n b");
    expect(lines.at(-1)).toEqual({ kind: "same", old: 50, new: 60, text: "b" });
  });

  test("lines that are not part of a hunk, such as the no-newline marker, are dropped", () => {
    const lines = patchLines("@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b");
    expect(lines.map((l) => l.kind)).toEqual(["hunk", "del", "add"]);
  });

  test("a malformed header is not a hunk and does not throw", () => {
    expect(patchLines("@@ garbage @@\n@@ -x +y @@")).toEqual([]);
    expect(patchLines("@@ -1 +1")).toEqual([]);
  });

  test("a patch of many thousand lines is numbered to the end", () => {
    const lines = patchLines(`@@ -1 +1 @@\n${"+x\n".repeat(20000)}+last`);
    expect(lines.at(-1)).toEqual({ kind: "add", old: 0, new: 20001, text: "last" });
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

  test("only additions sit on the right, and trailing changes are flushed", () => {
    const pairs = splitLines(patchLines("@@ -1 +1 @@\n+a\n+b"));
    expect(pairs.slice(1)).toEqual([
      { left: undefined, right: { kind: "add", old: 0, new: 1, text: "a" } },
      { left: undefined, right: { kind: "add", old: 0, new: 2, text: "b" } },
    ]);
  });

  test("no lines give no pairs", () => {
    expect(splitLines([])).toEqual([]);
  });
});
