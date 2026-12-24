import assert from "node:assert/strict";
import { chmodSync, readFileSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS, tempDir } from "../testkit/fixture.mjs";

const GH = `#!/bin/sh
echo "$*" >> "$(dirname "$0")/gh.log"
[ "$1 $2" = "run list" ] && cat "$(dirname "$0")/runs.json"
exit 0
`;

const workflow = (name) => readFileSync(join(TOOLS, "../.github/workflows", name), "utf8");

// main with two released versions and one change after them, and a `gh` that only writes down what it is asked.
function released() {
  const origin = repo({ "a.txt": "1\n" });
  origin.commit("first");
  origin.git("tag", "v1.0.0");
  origin.write({ "a.txt": "2\n" });
  origin.commit("second");
  origin.git("tag", "v1.1.0");
  origin.write({ "a.txt": "3\n" });
  origin.commit("not released");
  const r = repo();
  r.git("remote", "add", "origin", origin.dir);
  const bin = tempDir();
  for (const [name, text] of [
    ["gh", GH],
    ["gh.log", ""],
    ["runs.json", "[]"],
  ]) {
    writeFileSync(join(bin, name), text);
    chmodSync(join(bin, name), 0o755);
  }
  const env = { PATH: `${bin}${delimiter}${process.env.PATH}` };
  return {
    runs: (all) => writeFileSync(join(bin, "runs.json"), JSON.stringify(all)),
    upload: (...args) => r.node("release/testflight.mjs", args, { env }),
    started: () =>
      readFileSync(join(bin, "gh.log"), "utf8")
        .split("\n")
        .filter((l) => l.startsWith("workflow run")),
  };
}

test("the newest released version is uploaded, or the one that is named", () => {
  const r = released();
  assert.match(r.upload("--check").stdout, /Would upload v1\.1\.0/);
  assert.deepEqual(r.started(), []);
  assert.equal(r.upload().code, 0);
  assert.equal(r.upload("1.0.0").code, 0);
  assert.deepEqual(r.started(), [
    "workflow run testflight.yml --ref main -f tag=v1.1.0",
    "workflow run testflight.yml --ref main -f tag=v1.0.0",
  ]);
});

test("a version that is not released, or is uploaded already, starts nothing", () => {
  const r = released();
  const missing = r.upload("1.2.0");
  assert.equal(missing.code, 1);
  assert.match(missing.out, /v1\.2\.0 is not released/);

  const run = { displayTitle: "testflight: v1.1.0", url: "u" };
  r.runs([{ ...run, status: "in_progress", conclusion: "" }]);
  assert.match(r.upload().stdout, /v1\.1\.0 is uploading/);
  r.runs([{ ...run, status: "completed", conclusion: "success" }]);
  assert.match(r.upload().stdout, /v1\.1\.0 is uploaded/);
  assert.deepEqual(r.started(), []);

  r.runs([{ ...run, status: "completed", conclusion: "failure" }]);
  assert.equal(r.upload().code, 0);
  assert.equal(r.started().length, 1);
});

test("no workflow uploads to TestFlight by itself", () => {
  const triggers = workflow("testflight.yml").match(/^on:\n((?: .*\n)+)/m)[1];
  assert.deepEqual(triggers.match(/^ {2}\w+/gm), ["  workflow_dispatch"]);
  assert.doesNotMatch(workflow("release.yml"), /testflight\.yml|fastlane/);
});
