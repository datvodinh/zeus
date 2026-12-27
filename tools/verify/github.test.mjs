import assert from "node:assert/strict";
import { test } from "node:test";
import { coverage, dispatches } from "./github.mjs";

const want = new Map([
  ["apple", "A"],
  ["keeper", "K"],
]);
const digestOf = (sha) => ({ same: want, older: new Map([["apple", "other"]]) })[sha];
const run = (workflow, displayTitle, headSha, conclusion = "success", status = "completed") => ({
  workflow,
  displayTitle,
  headSha,
  conclusion,
  status,
});
const keeper = (title) => coverage(["keeper"], want, [run("native.yml", title, "same")], digestOf)[0].passed;
const apple = (runs) => coverage(["apple"], want, runs, digestOf)[0];

test("a run covers a lane when it tested these very files, all that changed in them, and passed", () => {
  for (const title of ["builds and quick checks", "the change", "the whole suite"])
    assert.equal(apple([run("apple.yml", `apple: ${title}`, "same")]).passed, true, title);
  for (const other of [
    run("apple.yml", "apple: the change", "older"),
    run("apple.yml", "apple: the change", "unknown"),
    run("apple.yml", "apple: only AppUITests/InboxTests", "same"),
    run("apple.yml", "apple: Mac pictures", "same"),
    run("apple.yml", "apple: the change", "same", "failure"),
    run("native.yml", "native: keeper", "same"),
  ])
    assert.equal(apple([other]).run, undefined, `${other.displayTitle} ${other.headSha}`);
});

test("a run that is still going is not started again, and is not a pass", () => {
  const going = apple([run("apple.yml", "apple: the change", "same", "", "in_progress")]);
  assert.equal(going.passed, false);
  assert.equal(going.run.status, "in_progress");
});

test("the keeper is covered only by a run that had it", () => {
  assert.equal(keeper("native: keeper desktop"), true);
  assert.equal(keeper("native: desktop"), false);
});

test("lanes of one workflow are one run", () => {
  assert.deepEqual(dispatches(["apple", "keeper", "windows"]), [
    ["workflow", "run", "apple.yml", "-f", "build_only=true"],
    ["workflow", "run", "native.yml"],
  ]);
  assert.deepEqual(dispatches(["windows"]), [["workflow", "run", "native.yml", "-f", "keeper=false"]]);
});
