import assert from "node:assert/strict";
import { test } from "node:test";
import { again } from "./e2e-go.mjs";

const failed = (pkg, ...names) =>
  `${names.map((n) => `--- FAIL: ${n} (1.00s)\n    a_test.go:1: no\n`).join("")}FAIL\nFAIL\texample.com/app/e2e/${pkg}\t9.1s\n`;
const passed = (pkg) => `ok  \texample.com/app/e2e/${pkg}\t9.1s\n`;

test("the few tests that failed run again, by package", () => {
  assert.deepEqual(
    [
      ...again(
        passed("auth") + failed("chat", "TestA", "TestB") + passed("files") + failed("inbox", "TestC"),
      ),
    ],
    [
      ["example.com/app/e2e/chat", ["TestA", "TestB"]],
      ["example.com/app/e2e/inbox", ["TestC"]],
    ],
  );
});

test("a break is not tried again: many tests, a package that did not build, a panic or a timeout", () => {
  for (const [what, output] of [
    ["four tests", failed("chat", "TestA", "TestB", "TestC", "TestD")],
    ["a build", `${failed("chat", "TestA")}FAIL\texample.com/app/e2e/inbox [build failed]\n`],
    ["a panic", `panic: test timed out after 20m0s\n${failed("chat", "TestA")}`],
    ["a package with no failed test", failed("chat")],
  ])
    assert.equal(again(output).size, 0, what);
});
