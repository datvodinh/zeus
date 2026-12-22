import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "affected/integration.sh");

test("the packages with an integration test are listed once, and no other", () => {
  const r = repo({
    "a/one_integration_test.go": "//go:build integration\n\npackage a\n",
    "a/two_integration_test.go": "//go:build integration\n\npackage a\n",
    "a/b/c_test.go": "//go:build linux && integration\n\npackage b\n",
    "unit/u_test.go": "package unit\n",
    "root_test.go": "//go:build integration\n\npackage root\n",
  });
  const out = r.run("bash", [SCRIPT, "--list"]);
  assert.equal(out.code, 0, out.stderr);
  assert.deepEqual(out.stdout.trim().split("\n").toSorted(), [".", "./a", "./a/b"]);
});

test("a module with no integration test fails, so a renamed tag is noticed", () => {
  const r = repo({ "unit/u_test.go": "package unit\n" });
  assert.equal(r.run("bash", [SCRIPT, "--list"]).code, 1);
});
