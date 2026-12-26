import { type ChangedFiles, type CheckRun, CheckRunSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { expect, test } from "vitest";
import { at } from "../../test/controlKit.ts";
import { changedFile } from "../../test/gitKit.ts";
import { pullVm } from "../../test/vm.ts";
import { checksWords, noLines, openAtFirst, pullWords, shortNames, workWords } from "./words.ts";

const run = (state: string): CheckRun => create(CheckRunSchema, { name: state, state });
const mixed = ["failed", "running", "passed", "passed"].map(run);

test.each([
  ["failed", mixed, "1 check failed"],
  ["running", mixed, "1 check running"],
  ["passed", mixed, "2 checks passed"],
  ["passed", [], "Checks passed"],
  ["none", mixed, ""],
  ["unknown", mixed, ""],
  ["", mixed, ""],
])("checks that are %j count their own kind: %#", (state, checks, want) => {
  expect(checksWords(state, checks)).toBe(want);
});

test.each([
  ["open", false, "#7 into main."],
  ["draft", false, "#7 into main. A draft"],
  ["closed", false, "#7 into main. Closed"],
  ["merged", false, "#7 into main. Merged"],
  ["merged", true, "#7 into main. Merged just now"],
])("a pull request that is %s (merged from here: %s) reads %j", (state, just, want) => {
  expect(pullWords(pullVm({ state }), just)).toBe(want);
});

const work = (over: Partial<ChangedFiles>) =>
  ({
    branch: "work/fix",
    machineName: "Studio",
    machineOnline: true,
    asOfMs: 0n,
    pushed: false,
    ...over,
  }) as ChangedFiles;

test.each([
  [{}, 0, "On work/fix, not pushed yet"],
  [{ pushed: true }, 0, "On work/fix, no pull request yet"],
  [{ machineOnline: false }, 0, "Studio is offline"],
  [{ machineOnline: false }, at(2026, 12, 16, 9, 5), "Studio is offline. As of 9:05"],
])("a thread's work with %j, saved at %i, reads %j", (over, asOf, want) => {
  expect(workWords(work({ ...over, asOfMs: BigInt(asOf) }))).toBe(want);
});

test.each([
  [{ binary: true }, "Binary file"],
  [{ truncated: true }, "Too large to show"],
  [{ oldPath: "a.ts" }, "Was a.ts"],
  [{}, "No changed lines"],
])("a file with %j and no lines says %j", (over, want) => {
  expect(noLines(changedFile({ patch: "", ...over }))).toBe(want);
});

test("a file goes by its name, with its folder where another has the same one", () => {
  const paths = ["a/index.ts", "b/c/index.ts", "index.ts", "src/main.ts"].map((path) => ({ path }));
  expect([...shortNames(paths).values()]).toEqual(["a/index.ts", "c/index.ts", "index.ts", "main.ts"]);
});

const sized = (path: string, additions: number) => changedFile({ path, additions, deletions: 0 });

test("files open until there are many lines; the one you came for opens whatever its size", () => {
  const files = [sized("a", 600), sized("b", 400), sized("c", 300), sized("d", 5000)];
  expect([...openAtFirst(files)]).toEqual(["a", "c"]);
  expect([...openAtFirst(files, "d")]).toEqual(["a", "c", "d"]);
});
