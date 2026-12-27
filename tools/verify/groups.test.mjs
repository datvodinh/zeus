import assert from "node:assert/strict";
import { test } from "node:test";
import { byText, repo } from "../testkit/fixture.mjs";
import { drove, parse, slice, taggedPackages } from "./group.mjs";
import { unread, wrongGroups } from "./groups.mjs";
import { reportOf } from "./suites.mjs";
import { lanes, linesOf, states } from "./tasks.mjs";

test("a group is named by its task, whole or in parts", () => {
  assert.deepEqual(parse("//e2e/go:group:inbox"), { name: "inbox", part: 1, of: 1 });
  assert.deepEqual(parse("//e2e/go:group:chat-2of5"), { name: "chat", part: 2, of: 5 });
});

test("the parts of a package hold each of its tests once", () => {
  const tests = ["TestE", "TestB", "TestA", "TestD", "TestC"];
  const parts = [1, 2, 3].map((p) => slice(tests, p, 3));
  assert.deepEqual(parts.flat().toSorted(byText), tests.toSorted(byText));
});

test("a package without a group, a missing part and a group without a package are wrong", () => {
  const names = ["//m:g:a", "//m:g:b-1of2", "//m:g:b-2of2"];
  assert.deepEqual(wrongGroups(names, ["a", "b"]), []);
  assert.equal(wrongGroups(names, ["a", "b", "c"]).length, 1);
  assert.equal(wrongGroups(names, ["b"]).length, 1);
  assert.equal(wrongGroups(names.slice(0, 2), ["a", "b"]).length, 1);
});

test("a file of a lane that is no source of its tasks is found, but not a mise.toml", () => {
  assert.deepEqual(unread(["a/b.go", "a/mise.toml", "mise.toml", "c.go"], new Set(["c.go"])), ["a/b.go"]);
});

test("the packages with a tagged test are listed once, and no other", () => {
  const r = repo({
    "a/one_integration_test.go": "//go:build integration\n\npackage a\n",
    "a/two_integration_test.go": "//go:build integration\n\npackage a\n",
    "a/b/c_test.go": "//go:build linux && integration\n\npackage b\n",
    "unit/u_test.go": "package unit\n",
    "root_test.go": "//go:build integration\n\npackage root\n",
  });
  assert.deepEqual(taggedPackages(r.dir, "integration"), [".", "a", "a/b"]);
});

test("the operations a group drove reach the check through its log, also from two lines", () => {
  const lines = [
    { listener: "app", op: "list", status: 200 },
    { listener: "app", op: "gone", status: 404 },
    { listener: "app", op: "odd", status: 200, error: "bad body" },
  ];
  const r = repo({ "cover/1.jsonl": `${lines.map((l) => JSON.stringify(l)).join("\n")}\n` });
  assert.deepEqual(drove(`${r.dir}/cover`), ["app:list"]);
  const log =
    "[//e2e/go:group:a] openapi-drove app:list app:open\n[x] ok\nopenapi-drove daemon:hello app:list\n";
  assert.deepEqual(
    reportOf(log).map((l) => JSON.parse(l).op),
    ["list", "open", "hello"],
  );
});

test("fewer lanes while the computer is busy, and never fewer than two", () => {
  assert.equal(lanes(20, 1), 6);
  assert.equal(lanes(20, 12), 4);
  assert.equal(lanes(20, 40), 2);
});

test("a skipped or restored task passed before, and any other state is a failure", () => {
  const tasks = ["passed", "skipped", "cached", "failed", "cancelled", "not_run"].map((status) => ({
    name: status,
    status,
  }));
  assert.deepEqual(
    [...states({ tasks }).values()],
    ["passed", "before", "before", "failed", "failed", "failed"],
  );
});

test("the lines of a failed task are its own", () => {
  assert.equal(linesOf("[a] one\n[b] two\n[a] three\n", "a"), "one\nthree");
  assert.equal(linesOf("one\ntwo\n", "a"), "one\ntwo");
});
