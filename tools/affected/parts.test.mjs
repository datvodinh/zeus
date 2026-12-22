import assert from "node:assert/strict";
import { readdirSync } from "node:fs";
import { join, resolve } from "node:path";
import { test } from "node:test";
import { byText, repo, TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "affected/parts.sh");
const SUITE = resolve(TOOLS, "../e2e/go");

function part(r, n, of, dir) {
  const out = r.run("bash", [SCRIPT, String(n), String(of), dir]);
  assert.equal(out.code, 0, out.stderr);
  return out.stdout.trim().split(" ").filter(Boolean);
}

function suite(seconds) {
  const files = { "parts.txt": "# seconds\n" };
  for (const [name, s] of Object.entries(seconds)) {
    files[`${name}/a_test.go`] = "package x\n";
    if (s !== null) files["parts.txt"] += `${name} ${s}\n`;
  }
  return repo(files);
}

test("packages are dealt longest first, each to the part with the least so far", () => {
  const r = suite({ a: 100, b: 90, c: 50, d: 40, e: 10 });
  assert.deepEqual(part(r, 1, 2, r.dir), ["./a", "./d", "./e"]);
  assert.deepEqual(part(r, 2, 2, r.dir), ["./b", "./c"]);
});

test("a package the file does not name counts as 60 seconds and is still run", () => {
  const r = suite({ a: 100, b: 70, fresh: null, c: 20 });
  assert.deepEqual(part(r, 1, 2, r.dir), ["./a", "./c"]);
  assert.deepEqual(part(r, 2, 2, r.dir), ["./b", "./fresh"]);
});

test("a folder without tests is in no part, and a nested one keeps its path", () => {
  const r = suite({ a: 10 });
  r.write({ "kit/kit.go": "package kit\n", "fakes/x/x_test.go": "package x\n" });
  assert.deepEqual(part(r, 1, 1, r.dir), ["./fakes/x", "./a"]);
});

test("a part outside the count is refused", () => {
  const r = suite({ a: 10 });
  for (const args of [["0", "4"], ["5", "4"], ["x", "4"], ["1"]]) {
    assert.equal(r.run("bash", [SCRIPT, ...args, r.dir]).code, 2, args.join(" "));
  }
});

test("the real suite's six parts hold every package with tests once", () => {
  const r = repo();
  const all = [1, 2, 3, 4, 5, 6].flatMap((n) => part(r, n, 6, SUITE));
  const withTests = readdirSync(SUITE, { recursive: true })
    .filter((f) => f.endsWith("_test.go"))
    .map((f) => `./${f.split("/").slice(0, -1).join("/") || "."}`);
  assert.deepEqual(all.toSorted(byText), [...new Set(withTests)].toSorted(byText));
});
