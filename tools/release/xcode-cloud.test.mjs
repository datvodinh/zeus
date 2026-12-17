import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "release/xcode-cloud.sh");
const SHA = "a".repeat(40);

// gh is a stand-in: the commit it names was pushed `age` seconds ago, and each read of the statuses gives the next
// of `states` (the last one from then on). "" is a commit with no status.
function check({ states = [""], age = 600, env = {} } = {}) {
  const bin = tempDir();
  const reads = join(bin, "reads");
  const pushed = new Date(Date.now() - age * 1000).toISOString().replace(/\.\d+Z$/, "Z");
  const list = states.map((s) => (s ? `[{"context":"App | TestFlight","state":"${s}"}]` : "[]"));
  writeFileSync(
    join(bin, "gh"),
    `#!/bin/sh
case "$2" in
  */statuses*)
    n=$(cat "${reads}" 2>/dev/null || echo 0)
    echo $((n + 1)) >"${reads}"
    case $n in
${list.map((json, i) => `      ${i === list.length - 1 ? "*" : i}) echo '${json}' ;;`).join("\n")}
    esac ;;
  *) echo "${SHA} ${pushed}" ;;
esac
`,
  );
  chmodSync(join(bin, "gh"), 0o755);
  const r = spawnSync("bash", [SCRIPT, "v1.2.0"], {
    env: {
      PATH: `${bin}:${process.env.PATH}`,
      GITHUB_REPOSITORY: "owner/repo",
      XCODE_CLOUD_POLL: "0",
      ...env,
    },
    encoding: "utf8",
  });
  return {
    code: r.status,
    stdout: r.stdout,
    err: r.stderr,
    reads: existsSync(reads) ? Number(readFileSync(reads, "utf8")) : 0,
  };
}

test("a commit Xcode Cloud left alone for two minutes is uploaded after one look", () => {
  const out = check({ states: [""], age: 600 });
  assert.equal(out.code, 0, out.err);
  assert.equal(out.stdout, "upload=true\n");
  assert.equal(out.reads, 1);
});

test("a commit pushed just now is watched until the two minutes are over", () => {
  const out = check({ states: [""], age: 0, env: { XCODE_CLOUD_WAIT: "1", XCODE_CLOUD_POLL: "0.2" } });
  assert.equal(out.stdout, "upload=true\n");
  assert.ok(out.reads > 1, `${out.reads} reads`);
});

test("a build Xcode Cloud failed or cancelled is uploaded", () => {
  for (const state of ["failure", "error"])
    assert.equal(check({ states: [state] }).stdout, "upload=true\n", state);
});

test("a queued build is followed to its end: cancelled is uploaded, built is left to Xcode Cloud", () => {
  const cancelled = check({ states: ["pending", "pending", "failure"], env: { CALLED: "true" } });
  assert.equal(cancelled.stdout, "upload=true\n");
  assert.equal(cancelled.reads, 3);
  const built = check({ states: ["pending", "success"], env: { CALLED: "true" } });
  assert.equal(built.code, 0, built.err);
  assert.equal(built.stdout, "upload=false\n");
});

test("by hand, a commit Xcode Cloud built is refused; force uploads it without looking", () => {
  const refused = check({ states: ["success"] });
  assert.equal(refused.code, 1);
  assert.match(refused.err, /run with force only when Xcode Cloud is down/);
  const forced = check({ states: ["success"], env: { FORCE: "true" } });
  assert.equal(forced.stdout, "upload=true\n");
  assert.equal(forced.reads, 0);
});
