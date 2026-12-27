import assert from "node:assert/strict";
import { chmodSync, readFileSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { repo, tempDir } from "../testkit/fixture.mjs";
import { MISE } from "../testkit/mise.mjs";

const GH = `#!/bin/sh
echo "$*" >> "$(dirname "$0")/gh.log"
[ "$1 $2" = "run list" ] && cat "$(dirname "$0")/runs.json"
case "$2" in */status) cat "$(dirname "$0")/statuses.json" ;; esac
exit 0
`;

// main on a GitHub of its own, one change since v1.0.0, and a `gh` and a `mise` that only write down what they are asked.
function seeded(changes) {
  const origin = repo({
    "CHANGELOG.md": "# Changelog\n\n## 1.0.0 (2026-01-01)\n\n### Broker\n\n- First.\n",
    "README.md": "# repo\n",
  });
  origin.tool("release/changelog.mjs");
  origin.commit("first");
  origin.git("tag", "v1.0.0");
  origin.write(changes);
  origin.commit("A change");
  const r = repo();
  r.git("remote", "add", "origin", origin.dir);
  r.git("fetch", "-q", "--tags", "origin", "main");
  r.git("reset", "-q", "--hard", "origin/main");
  const bin = tempDir();
  for (const [name, text] of [
    ["gh", GH],
    ["mise", MISE],
    ["ran", ""],
    ["gh.log", ""],
    ["runs.json", "[]"],
    ["statuses.json", "[]"],
  ]) {
    writeFileSync(join(bin, name), text);
    chmodSync(join(bin, name), 0o755);
  }
  const env = {
    PATH: `${bin}${delimiter}${process.env.PATH}`,
    XDG_CACHE_HOME: bin,
    RAN: join(bin, "ran"),
    E2E_DATABASE_URL: "postgres://none",
  };
  return Object.assign(r, {
    origin,
    runs: (all) => writeFileSync(join(bin, "runs.json"), JSON.stringify(all)),
    statuses: (all) => writeFileSync(join(bin, "statuses.json"), JSON.stringify(all)),
    start: (args = [], more = {}) => r.node("release/start.mjs", args, { env: { ...env, ...more } }),
    started: () => readFileSync(join(bin, "gh.log"), "utf8").includes("workflow run release.yml --ref main"),
  });
}

test("a release starts once the builds and quick checks of everything since the last one passed here", () => {
  const r = seeded({ "worker/sandbox/a.py": "x\n" });
  const broken = r.start([], { BREAK: "sandbox" });
  assert.equal(broken.code, 1);
  assert.match(broken.out, /Not released: fix what failed/);
  assert.equal(r.start(["--check"]).code, 0);
  assert.equal(r.started(), false);

  const out = r.start();
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /1\.0\.1[\s\S]*A change/);
  assert.match(out.stdout, /left to the daily run: e2e-go, e2e-web/);
  assert.equal(r.started(), true);
});

test("with nothing to release, a loose file or a commit that is not main's tip, nothing starts", () => {
  const none = seeded({ "docs/a.md": "x\n" });
  assert.match(none.start().stdout, /Nothing to release/);

  const r = seeded({ "worker/sandbox/a.py": "x\n" });
  r.write({ "b.txt": "x\n" });
  assert.match(r.start().out, /not committed/);
  r.commit();
  assert.match(r.start().out, /check out origin\/main/);
  assert.equal(none.started() || r.started(), false);
});

test("a change to the Apple apps waits for its run on a Mac, unless told not to", () => {
  const r = seeded({ "apps/apple/a.swift": "x\n" });
  assert.match(r.start().out, /GitHub has not passed apple/);
  assert.equal(r.started(), false);

  const headSha = r.git("rev-parse", "HEAD").trim();
  r.runs([
    {
      status: "completed",
      conclusion: "success",
      displayTitle: "apple: builds and quick checks",
      headSha,
      url: "u",
    },
  ]);
  assert.equal(r.start().code, 0);
  assert.equal(r.started(), true);
  assert.equal(seeded({ "apps/apple/a.swift": "x\n" }).start(["--without-github"]).code, 0);
});

test("the Apple apps may have been built on a Mac of our own instead", () => {
  const r = seeded({ "apps/apple/a.swift": "x\n" });
  r.statuses([{ context: "apple-on-a-mac", state: "failure" }]);
  assert.match(r.start().out, /GitHub has not passed apple/);
  r.statuses([{ context: "apple-on-a-mac", state: "success" }]);
  assert.equal(r.start().code, 0);
  assert.equal(r.started(), true);
});
