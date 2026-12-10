import assert from "node:assert/strict";
import { chmodSync, existsSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "formal/check.sh");

// TLC itself is slow and needs the jar: a stand-in java exits with the code each config is given, and a stand-in
// curl writes a jar that is not the pinned one. The real run is `mise run formal`.
function standIns(codes) {
  const bin = tempDir();
  const table = Object.entries(codes)
    .map(([cfg, code]) => `  ${cfg}) exit ${code} ;;`)
    .join("\n");
  writeFileSync(
    join(bin, "java"),
    `#!/bin/sh
[ "$1" = -version ] && exit 0
cfg=""; while [ $# -gt 0 ]; do [ "$1" = -config ] && cfg="$2"; shift; done
echo "checked $cfg"
case "$cfg" in
${table}
  *) exit 0 ;;
esac
`,
  );
  writeFileSync(
    join(bin, "curl"),
    `#!/bin/sh
while [ $# -gt 0 ]; do [ "$1" = -o ] && echo "not the jar" > "$2"; shift; done
`,
  );
  chmodSync(join(bin, "java"), 0o755);
  chmodSync(join(bin, "curl"), 0o755);
  return bin;
}

const MODELS = {
  "formal/Runs.tla": "---- MODULE Runs ----\n====\n",
  "formal/Runs.cfg": "Fixed = TRUE\n",
  "formal/Runs.before.cfg": "Fixed = FALSE\n",
  "formal/Delivery.tla": "---- MODULE Delivery ----\n====\n",
  "formal/Delivery.cfg": "Fixed = TRUE\n",
  "formal/Delivery.before.cfg": "Fixed = FALSE\n",
};

function check({ codes = {}, drop = [], env = {} } = {}) {
  const r = repo(MODELS);
  r.remove(...drop);
  const bin = standIns({ "Runs.before.cfg": 12, "Delivery.before.cfg": 13, ...codes });
  return r.run("bash", [SCRIPT, join(r.dir, "formal")], {
    env: { TLA2TOOLS_JAR: "/nowhere/tla2tools.jar", ...env, PATH: `${bin}:/usr/bin:/bin` },
  });
}

test("every .cfg passing and every .before.cfg ending in a violation passes", () => {
  const out = check();
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /ok {3}Runs\.cfg\n/);
  assert.match(out.stdout, /ok {3}Runs\.before\.cfg fails as it should \(exit 12\)/);
  assert.match(out.stdout, /ok {3}Delivery\.before\.cfg fails as it should \(exit 13\)/);
  assert.match(out.stdout, /formal: ok \(2 models\)/);
});

test("a model that breaks fails the check, naming its config", () => {
  const out = check({ codes: { "Runs.cfg": 12 } });
  assert.equal(out.code, 1, out.out);
  assert.match(out.stdout, /FAIL Runs\.cfg: exit 12/);
  assert.match(out.stdout, /checked Runs\.cfg/);
  assert.match(out.stderr, /formal: failed: Runs\.cfg/);
});

test("a .before.cfg that no longer fails, or cannot be checked, fails the check", () => {
  const passes = check({ codes: { "Delivery.before.cfg": 0 } });
  assert.equal(passes.code, 1, passes.out);
  assert.match(passes.stdout, /FAIL Delivery\.before\.cfg: passes: the counterexample it keeps is gone/);

  const parse = check({ codes: { "Runs.before.cfg": 150 } });
  assert.equal(parse.code, 1, parse.out);
  assert.match(parse.stdout, /FAIL Runs\.before\.cfg: exit 150, not a violation \(12 or 13\)/);
});

test("a model without both configs fails", () => {
  const out = check({ drop: ["formal/Runs.before.cfg"] });
  assert.equal(out.code, 1, out.out);
  assert.match(out.stdout, /FAIL Runs\.before\.cfg: missing/);
});

test("a fetched jar that is not the pinned one is removed and nothing is checked", () => {
  const cache = tempDir();
  const out = check({ env: { TLA2TOOLS_JAR: "", XDG_CACHE_HOME: cache } });
  assert.equal(out.code, 1, out.out);
  assert.match(
    out.stderr,
    /tla2tools\.jar 1\.7\.4 has SHA-256 \w+, not the pinned \w+: removed, nothing was checked/,
  );
  assert.doesNotMatch(out.stdout, /checked/);
  assert.equal(existsSync(join(cache, "tla2tools/1.7.4/tla2tools.jar")), false);
});
