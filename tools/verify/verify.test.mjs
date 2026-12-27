import assert from "node:assert/strict";
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { repo, tempDir } from "../testkit/fixture.mjs";
import { MISE } from "../testkit/mise.mjs";
import { parseArgs, pushed } from "./verify.mjs";

const ZERO = "0".repeat(40);
const refs = (sha) => `refs/heads/a ${sha} refs/heads/a ${ZERO}\n`;

// A repository with a main to compare with, and that `mise`.
function seeded() {
  const r = repo({ "README.md": "# repo\n" });
  r.commit("first");
  r.git("update-ref", "refs/remotes/origin/main", "HEAD");
  const bin = tempDir();
  const ran = join(bin, "ran");
  writeFileSync(join(bin, "mise"), MISE, { mode: 0o755 });
  const env = {
    PATH: `${bin}${delimiter}${process.env.PATH}`,
    XDG_CACHE_HOME: bin,
    RAN: ran,
    E2E_DATABASE_URL: "postgres://none",
  };
  return Object.assign(r, {
    // The tasks one run of verify started, and how it ended.
    verify: (args = [], more = {}, input = "") => {
      writeFileSync(ran, "");
      const line = `printf '%s' "$REFS" | "$NODE" "$VERIFY" "$@"`;
      const file = new URL("verify.mjs", import.meta.url).pathname;
      const out = r.run("sh", ["-c", line, "sh", ...args], {
        env: { ...env, REFS: input, NODE: process.execPath, VERIFY: file, ...more },
      });
      const lines = readFileSync(ran, "utf8").split("\n").filter(Boolean);
      return { ...out, ran: lines.filter((l) => !l.startsWith("rule ")) };
    },
    head: () => r.git("rev-parse", "HEAD").trim(),
  });
}

const SIDECAR = "//worker/sandbox:check";
const GO_SUITE = ["//e2e/go:group:*", "//e2e/go:sandbox"];
const PROGRAMS = [...GO_SUITE, "//apps/pwa:e2e:*"];

test("a change runs the tasks of the lanes it touches", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  assert.deepEqual(r.verify(["--e2e"]).ran, [SIDECAR, ...PROGRAMS]);

  r.git("update-ref", "refs/remotes/origin/main", "HEAD");
  r.write({ "docs/a.md": "x\n", "apps/apple/a.swift": "x\n" });
  r.commit();
  const other = r.verify();
  assert.deepEqual(other.ran, []);
  assert.match(other.stdout, /only a Mac or Windows can test apple/);

  r.write({ "e2e/go/inbox/a_test.go": "x\n" });
  r.commit();
  assert.deepEqual(r.verify(["--e2e"]).ran, GO_SUITE);
});

test("the end-to-end suites wait until the rest passes", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify(["--e2e"], { BREAK: SIDECAR });
  assert.equal(out.code, 1);
  assert.deepEqual(out.ran, [SIDECAR]);
  assert.match(out.stderr, /sandbox:check FAILED\n--- FAIL: TestBroken[\s\S]*end-to-end\]: not run/);
});

test("a group that failed runs once more by itself, and what passed only then is named", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const web = "//apps/pwa:e2e:*";
  const stalled = r.verify(["--e2e"], { ONCE: web });
  assert.equal(stalled.code, 0, stalled.out);
  assert.deepEqual(stalled.ran, [SIDECAR, ...PROGRAMS, web]);
  assert.match(stalled.stdout, /Passed on the second try: .*TestBroken/);

  assert.equal(r.verify(["--e2e"], { BREAK: web }).code, 1);
});

test("a run waits for its turn only when a group of its suite is not remembered", () => {
  const r = seeded();
  r.write({ "e2e/go/inbox/a_test.go": "x\n" });
  r.commit();
  const caches = tempDir();
  const kept = join(caches, "mise/task-artifacts/v2");
  mkdirSync(kept, { recursive: true });
  writeFileSync(join(kept, "known.json"), "{}");
  const turn = join(caches, "app-verify-e2e.lock");
  const waits = (known) => {
    rmSync(turn, { force: true });
    const out = r.verify(["--e2e"], { KNOWN: known.join(" "), XDG_CACHE_HOME: caches });
    assert.deepEqual([out.code, out.ran], [0, GO_SUITE], out.out);
    return existsSync(turn);
  };
  assert.equal(waits(GO_SUITE), false);
  assert.equal(waits(GO_SUITE.slice(1)), true);
});

test("a change that breaks a quick rule runs nothing else", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify([], { BREAK: "lint.sh" });
  assert.equal(out.code, 1);
  assert.deepEqual(out.ran, []);
});

test("the end-to-end suites are left to the daily run, unless they are asked for", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const out = r.verify([]);
  assert.deepEqual(out.ran, [SIDECAR]);
  assert.match(out.stdout, /left to the daily run: e2e-go, e2e-web/);
  assert.deepEqual(r.verify(["e2e-web"]).ran, ["//apps/pwa:e2e:*"]);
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
  const last = refs(r.head());
  assert.deepEqual(r.verify(["--push"], {}, last).ran, [SIDECAR]);
  r.write({ "worker/sandbox/next.py": "x\n" });
  const passed = r.verify(["--push"], {}, last);
  assert.deepEqual([passed.code, passed.ran], [0, []]);
});

test("a commit counts as passed only when the folder held it from the start to the end", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const during = `echo y > ${r.dir}/worker/sandbox/a.py`;
  assert.equal(r.verify([], { DURING: during }).code, 0);
  assert.match(r.verify(["--push"], {}, refs(r.head())).stderr, /worker\/sandbox\/a\.py/);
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

test("--list runs nothing and says what passed before, and a lane by name runs whatever changed", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const kept = join(tempDir(), "mise/task-artifacts/v2");
  mkdirSync(kept, { recursive: true });
  writeFileSync(join(kept, "known.json"), "{}");
  // As in the checks of a release, which remembers them in a folder of its own.
  process.env.MISE_TASK_CACHE_DIR = tempDir();
  const out = r.verify(["--list", "--e2e"], { KNOWN: SIDECAR, XDG_CACHE_HOME: join(kept, "../../..") });
  assert.deepEqual(out.ran, []);
  assert.match(out.stdout, /python, e2e-go, e2e-web: 1 passed before/);
  assert.match(out.stdout, /to run: \/\/e2e\/go:group/);
  assert.deepEqual(r.verify(["formal"]).ran, ["//:formal"]);
  assert.throws(() => parseArgs(["e2e"]), /not a lane/);
});

test("--list says that a task passed only for the files it passed with, in any folder", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n" });
  r.commit();
  const toRun = (args = []) => /to run: (.*)/.exec(r.verify(["--list", ...args]).stdout)[1];
  assert.equal(toRun(), SIDECAR);
  assert.equal(r.verify([], { BREAK: SIDECAR }).code, 1);
  assert.equal(toRun(), SIDECAR);
  assert.equal(r.verify().code, 0);
  assert.equal(toRun(), "nothing");

  r.write({ "worker/sandbox/a.py": "y\n" });
  assert.equal(toRun(), SIDECAR);
  assert.equal(r.verify([], { DURING: `echo z > ${r.dir}/worker/sandbox/a.py` }).code, 0);
  assert.equal(toRun(), SIDECAR);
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
