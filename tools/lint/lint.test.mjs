import assert from "node:assert/strict";
import { symlinkSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { byText, repo, tempDir } from "../testkit/fixture.mjs";

const FOUR = "// one\n// two\n// three\n// four\n";

// PATH holds node and the system's own tools only, so every lane with a linter of its own finds it missing.
function fixture(files = {}) {
  const r = repo({ "README.md": "# repo\n", ...files });
  for (const tool of ["lint/lint.sh", "lint/comments.mjs", "lint/colors.mjs"]) r.tool(tool);
  r.commit("first");
  const bin = tempDir();
  symlinkSync(process.execPath, join(bin, "node"));
  const lint = (...args) =>
    r.run("sh", [join(r.dir, "tools/lint/lint.sh"), ...args], { env: { PATH: `${bin}:/usr/bin:/bin` } });
  return { r, lint };
}

test("an unknown argument is refused with exit code 2 before anything runs", () => {
  const { lint } = fixture();
  for (const arg of ["--nope", "java", "--Staged"]) {
    const out = lint(arg);
    assert.equal(out.code, 2);
    assert.equal(out.out, `lint: unknown argument ${arg}\n`);
  }
});

test("--staged with nothing staged, or with a file in no lane, runs nothing", () => {
  const { r, lint } = fixture();
  assert.deepEqual([lint("--staged").code, lint("--staged").out], [0, ""]);
  r.write({ LICENSE: "MIT\n", "design/components.json": "{}\n" });
  r.git("add", "-A");
  assert.deepEqual([lint("--staged").code, lint("--staged").out], [0, ""]);
});

test("--staged runs the lanes of the staged files and fails on what they find", () => {
  const { r, lint } = fixture();
  r.write({ "docs/a.md": "# A\n", "deploy/run.sql": FOUR.replaceAll("//", "--") });
  r.git("add", "-A");
  const out = lint("--staged");
  assert.equal(out.code, 1);
  assert.match(out.stdout, /^lint\[comments\]: node tools\/lint\/comments\.mjs --staged$/m);
  assert.match(out.stdout, /deploy\/run\.sql:1 {2}COMMENT001/);
  assert.match(out.stderr, /^lint: failed: comments\. Fix what it names, or run: mise run lint:fix$/m);
  assert.doesNotMatch(out.out, /lint: ok/);
});

test("--staged ignores what is not staged and what the commit deletes", () => {
  const { r, lint } = fixture({ "broker/old.go": "package old\n" });
  r.write({ "docs/a.md": "# A\n" });
  r.git("add", "-A");
  r.write({ "deploy/run.sql": FOUR.replaceAll("//", "--") });
  r.git("rm", "-q", "broker/old.go");
  const out = lint("--staged");
  assert.equal(out.code, 0, out.out);
  assert.equal(out.stdout, "lint[comments]: node tools/lint/comments.mjs --staged\nlint: ok\n");
});

test("a lane whose tool is missing is skipped with a warning and does not fail the run", () => {
  const { lint } = fixture();
  const out = lint("proto", "actions");
  assert.equal(out.code, 0, out.out);
  assert.match(out.stderr, /^lint\[proto\]: skipped, buf is not installed \(mise install\)$/m);
  assert.match(out.stderr, /^lint\[actions\]: skipped, actionlint is not installed \(mise install\)$/m);
  assert.match(out.stderr, /^lint: skipped: proto actions$/m);
  assert.equal(out.stdout, "lint: ok\n");
});

test("each path selects its lanes: the language's, comments for source, colors for what can write one", () => {
  const cases = [
    ["broker/a.go", ["go", "comments"]],
    ["e2e/go/a_test.go", ["go", "comments"]],
    ["apps/shared/core/a.rs", ["rust", "comments"]],
    ["proto/a.proto", ["proto", "comments"]],
    [".github/workflows/a.yml", ["actions", "comments"]],
    ["docs/a.md", ["comments"]],
    ["design/tokens.json", ["colors"]],
    ["apps/pwa/app/src/a.png", ["colors", "ts"]],
    ["worker/sandbox/a.py", ["python", "comments"]],
  ];
  for (const [path, lanes] of cases) {
    const { r, lint } = fixture({ "design/tokens.json": "{}\n" });
    r.write({ [path]: "x\n" });
    r.git("add", "-A");
    const out = lint("--staged");
    const ran = new Set([...out.out.matchAll(/^lint\[(\w+)\]/gm)].map((m) => m[1]));
    assert.deepEqual([...ran].toSorted(byText), lanes.toSorted(byText), path);
  }
});

test("--changed reads the branch against the base it is given, committed and not", () => {
  const { r, lint } = fixture();
  r.write({ "deploy/a.sql": FOUR.replaceAll("//", "--") });
  r.commit("second");
  r.git("tag", "base");
  assert.deepEqual([lint("--changed", "base").code, lint("--changed", "base").out], [0, ""]);

  r.write({ "README.md": "# repo, edited\n" });
  const edited = lint("--changed", "base");
  assert.equal(edited.stdout, "lint[comments]: node tools/lint/comments.mjs base\nlint: ok\n");

  const first = lint("--changed", "no-such-ref");
  assert.equal(first.code, 1, first.out);
  assert.match(first.stdout, /deploy\/a\.sql:1 {2}COMMENT001/);
});

test("named lanes run whatever changed, and --fix has nothing to rewrite for comments", () => {
  const { r, lint } = fixture();
  r.write({ "deploy/a.sql": FOUR.replaceAll("//", "--") });
  r.git("add", "-A");
  const out = lint("comments");
  assert.equal(out.code, 1);
  assert.match(out.stdout, /^lint\[comments\]: node tools\/lint\/comments\.mjs origin\/main$/m);
  assert.deepEqual([lint("--fix", "comments").code, lint("--fix", "comments").stdout], [0, "lint: ok\n"]);
});

test("the colors lane runs the color check and reports its failure", () => {
  const { lint } = fixture({ "design/tokens.json": "{ not json" });
  const out = lint("colors");
  assert.equal(out.code, 1);
  assert.match(out.stdout, /^lint\[colors\]: node tools\/lint\/colors\.mjs$/m);
  assert.match(out.stderr, /^lint: failed: colors\./m);
});
