import assert from "node:assert/strict";
import { chmodSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { repo, tempDir } from "../testkit/fixture.mjs";
import { parseArgs, pushed, stepsOf } from "./verify.mjs";

const RULES = /^(node tools\/|tools\/lint\/)/;
const ZERO = "0".repeat(40);
const refs = (sha) => `refs/heads/a ${sha} refs/heads/a ${ZERO}\n`;

// A repository with a main to compare with, and a `mise` that writes down each command, failing those that hold $BREAK.
function seeded() {
  const r = repo({ "README.md": "# repo\n" });
  r.commit("first");
  r.git("update-ref", "refs/remotes/origin/main", "HEAD");
  const bin = tempDir();
  const ran = join(bin, "ran");
  const stub = `#!/bin/sh\nshift 4\necho "$1" >> ${ran}\neval "$DURING"\n[ -z "$BREAK" ] || case "$1" in *"$BREAK"*) echo broken; exit 1 ;; esac\n`;
  r.run("sh", ["-c", `cat > ${join(bin, "mise")} <<'EOF'\n${stub}EOF`]);
  chmodSync(join(bin, "mise"), 0o755);
  const env = { PATH: `${bin}${delimiter}${process.env.PATH}`, XDG_CACHE_HOME: bin, E2E: "" };
  return Object.assign(r, {
    // The commands one run of verify started, and how it ended.
    verify: (args = [], more = {}, input = "") => {
      r.run("sh", ["-c", `: > ${ran}`]);
      const line = `printf '%s' "$REFS" | "$NODE" "$VERIFY" "$@"`;
      const file = new URL("verify.mjs", import.meta.url).pathname;
      const out = r.run("sh", ["-c", line, "sh", ...args], {
        env: { ...env, REFS: input, NODE: process.execPath, VERIFY: file, ...more },
      });
      return {
        ...out,
        ran: r
          .run("cat", [ran])
          .stdout.split("\n")
          .filter((l) => l && !RULES.test(l)),
      };
    },
    head: () => r.git("rev-parse", "HEAD").trim(),
  });
}

const SIDECAR = "mise run //worker/sandbox:check && cd worker/sandbox && uv build";
const CORE = ["mise run e2e:go", "tools/verify/sandbox.sh", "mise run e2e:web"];

test("the lanes a change touches run once, and again only when a file that feeds them changed", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  assert.deepEqual(r.verify().ran, [SIDECAR, ...CORE]);
  assert.deepEqual(r.verify().ran, []);

  r.write({ "docs/a.md": "x\n", "apps/apple/a.swift": "x\n" });
  r.commit();
  const other = r.verify();
  assert.deepEqual(other.ran, []);
  assert.match(other.stdout, /only a Mac or Windows can test apple/);

  r.write({ "e2e/go/inbox/a_test.go": "x\n" });
  r.commit();
  assert.deepEqual(r.verify().ran, CORE.slice(0, 2));
});

test("what failed is not remembered, and the end-to-end suites wait until the rest passes", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify([], { BREAK: "sandbox:check" });
  assert.equal(out.code, 1);
  assert.deepEqual(out.ran, [SIDECAR]);
  assert.match(out.stderr, /broken[\s\S]*failed: python, e2e-go, e2e-web/);

  assert.equal(r.verify([], { BREAK: "e2e:web" }).code, 1);
  assert.deepEqual(r.verify().ran, ["mise run e2e:web"]);
});

test("a change that breaks a quick rule runs nothing else, also when its tests passed before", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify([], { BREAK: "lint.sh" });
  assert.equal(out.code, 1);
  assert.deepEqual(out.ran, []);
  assert.equal(r.verify().code, 0);
  assert.equal(r.verify([], { BREAK: "lint.sh" }).code, 1);
});

test("a change that is not committed is tested and not remembered", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  assert.equal(r.verify().ran.length, 4);
  assert.equal(r.verify().ran.length, 4);

  r.commit();
  const during = `touch worker/sandbox/late.py`;
  assert.match(r.verify([], { DURING: during }).stdout, /python\]: not remembered/);
});

test("E2E=0 leaves the end-to-end suites out and does not count them as passed", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify([], { E2E: "0" });
  assert.deepEqual(out.ran, [SIDECAR]);
  assert.match(out.stdout, /E2E=0 leaves out e2e-go, e2e-web/);
  assert.deepEqual(r.verify().ran, CORE);
});

test("a push is tested as it is committed: loose files of its lanes and another branch's commit stop it", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const first = r.head();

  r.write({ "worker/sandbox/b.py": "x\n" });
  const loose = r.verify(["--push"], {}, refs(first));
  assert.equal(loose.code, 1);
  assert.deepEqual(loose.ran, []);
  assert.match(loose.stderr, /worker\/sandbox\/b\.py/);

  r.commit();
  assert.match(r.verify(["--push"], {}, refs(first)).stderr, /check out/);

  r.write({ "notes.txt": "x\n" });
  assert.equal(r.verify(["--push"], {}, refs(r.head())).code, 0);
  assert.deepEqual(r.verify(["--push"], {}, refs(r.head())).ran, []);
});

test("a branch that shares nothing with main has nothing to test", () => {
  const r = seeded();
  r.git("checkout", "-q", "--orphan", "pictures");
  r.write({ "broker/a.go": "x\n" });
  r.commit();
  const out = r.verify(["--push"], {}, `refs/heads/pictures ${r.head()} refs/heads/pictures ${ZERO}\n`);
  assert.equal(out.code, 0, out.out);
  assert.deepEqual(out.ran, []);
});

test("--list runs nothing, and a lane by name runs whatever changed", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify(["--list"]);
  assert.deepEqual(out.ran, []);
  assert.match(out.stdout, /to run: python, e2e-go, e2e-web/);
  assert.deepEqual(r.verify(["formal"]).ran, ["mise run formal"]);
  assert.throws(() => parseArgs(["e2e"]), /not a lane/);
});

test("a contract change runs both end-to-end suites at once, under the OpenAPI check", () => {
  const steps = new Map(stepsOf(["e2e-web", "e2e-go"], ["proto", "e2e-go", "e2e-web"]));
  assert.deepEqual(
    steps.get("e2e-go").map(([, command]) => command),
    ["mise run e2e:openapi", "tools/verify/sandbox.sh"],
  );
  assert.deepEqual(steps.get("e2e-web"), []);
  assert.equal(new Map(stepsOf(["e2e-web"], ["proto", "e2e-go", "e2e-web"])).get("e2e-web").length, 1);
});

test("a push of a tag or of a deleted branch carries no commit to test", () => {
  const sha = "a".repeat(40);
  assert.deepEqual(
    pushed(`(delete) ${ZERO} refs/heads/a ${sha}\nrefs/tags/v1 ${sha} refs/tags/v1 ${ZERO}\n`),
    [],
  );
  assert.deepEqual(pushed(`refs/heads/a ${sha} refs/heads/a ${ZERO}\nHEAD ${sha} refs/heads/b ${ZERO}\n`), [
    sha,
  ]);
  assert.deepEqual(pushed(""), []);
});
