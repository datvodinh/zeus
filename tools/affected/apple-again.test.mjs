import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { join } from "node:path";
import { test } from "node:test";
import { TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "affected/apple-again.sh");
const at = (name, what) => `2026-12-22T11:46:43Z Test Case '-[AppUITests.${name}]' ${what}`;
const start = (name, i = 1) => at(name, `started (Iteration ${i} of 2).`);
const pass = (name) => at(name, "passed (60.1 seconds).");
const fail = (name) => at(name, "failed (76.7 seconds).");
const hang = (name) => at(name, "exceeded execution time allowance of 4 minutes. The test may have hung.");

function run(lines, ...args) {
  return spawnSync("bash", [SCRIPT, ...args], { input: `${lines.join("\n")}\n`, encoding: "utf8" });
}
function again(...lines) {
  const out = run(lines);
  assert.equal(out.status, 0, out.stderr);
  return out.stdout.trim().split("\n").filter(Boolean);
}

test("a test that hung, or whose runner died, gets the try it never had", () => {
  const a = "DesktopTests testControl";
  const b = "ChatLinesTests testReport";
  const c = "InboxTests testAsk";
  assert.deepEqual(
    again(
      start(a),
      hang(a),
      start(b),
      fail(b),
      start(c),
      start("ChatTests testSend"),
      pass("ChatTests testSend"),
    ),
    [
      "AppUITests/DesktopTests/testControl",
      "AppUITests/ChatLinesTests/testReport",
      "AppUITests/InboxTests/testAsk",
    ],
  );
});

test("a test that passed, was skipped or passed on its second try is left alone", () => {
  const a = "ChatTests testSend";
  const b = "ShotsTests testBoards";
  assert.deepEqual(
    again(start(a), fail(a), start(a, 2), pass(a), start(b), at(b, "skipped (0.2 seconds).")),
    [],
  );
});

test("a test that failed twice is a break: nothing runs again, not even another that hung", () => {
  const a = "ChatTests testSend";
  const b = "DesktopTests testControl";
  assert.deepEqual(again(start(b), hang(b), start(a), fail(a), start(a, 2), fail(a)), []);
  assert.deepEqual(again(start(a), fail(a), start(a, 2), hang(a)), []);
});

test("more than three such tests are a break too", () => {
  const four = [1, 2, 3, 4].map((i) => `ChatTests testNumber${i}`);
  assert.deepEqual(again(...four.flatMap((t) => [start(t), hang(t)])), []);
  assert.equal(again(...four.slice(1).flatMap((t) => [start(t), hang(t)])).length, 3);
});

test("the second run counts only when every named test passed in it", () => {
  const ids = ["AppUITests/ChatTests/testSend", "AppUITests/ChatTests/testSendTwice"];
  const [a, b] = ["ChatTests testSend", "ChatTests testSendTwice"];
  assert.equal(run([pass(a), pass(b)], "--passed", ...ids).status, 0);
  assert.equal(run([pass(b)], "--passed", ...ids).status, 1);
  assert.equal(run([pass(a), start(b), fail(b)], "--passed", ...ids).status, 1);
  assert.equal(run(["Executed 0 tests, with 0 failures"], "--passed", ids[0]).status, 1);
  assert.equal(run([pass(a)], "--passed").status, 2);
});
