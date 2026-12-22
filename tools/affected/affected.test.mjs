import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "affected/affected.sh");
const ALL = ["proto", "go", "rust", "ts", "python", "apple", "desktop", "e2e"];

function seeded() {
  const r = repo({ "README.md": "# repo\n", ".gitignore": "ignored/\n" });
  r.commit("first");
  return r;
}

function lanes(r, ...args) {
  const out = r.run("bash", [SCRIPT, ...args]);
  assert.equal(out.code, 0, out.stderr);
  return out.stdout.split("\n").filter(Boolean);
}

// docs/engineering/ci.md, "Lanes": one case a row, plus the paths the script adds to a row.
const LINUX = ["proto", "go", "rust", "ts", "python", "desktop", "e2e"];
const TABLE = [
  ["proto/protocol/v1/thread.proto", ALL],
  ["design/tokens.json", ALL],
  ["mise.toml", ALL],
  [".github/workflows/ci.yml", LINUX],
  [".github/actions/tools/action.yml", ALL],
  ["tools/affected/tools-key.sh", ALL],
  [".github/workflows/apple.yml", ["apple"]],
  [".github/workflows/desktop.yml", ["desktop"]],
  ["shared/db/db.go", ["go", "e2e"]],
  ["project/threads/threads.go", ["go", "e2e"]],
  ["broker/cmd/broker/main.go", ["go", "e2e"]],
  ["worker/daemon/daemon.go", ["go", "e2e"]],
  ["deploy/Caddyfile", ["go", "e2e", "ts"]],
  ["compose.yaml", ["go", "e2e", "ts"]],
  [".env.example", ["go", "e2e", "ts"]],
  ["apps/shared/Cargo.lock", ["rust", "apple", "desktop", "ts", "e2e"]],
  ["apps/shared/protocol/src/lib.rs", ["rust", "apple", "ts", "e2e"]],
  ["apps/shared/client-core/src/lib.rs", ["rust", "apple", "ts", "e2e"]],
  ["apps/shared/wasm/src/lib.rs", ["rust", "ts", "e2e"]],
  ["apps/shared/ffi/src/lib.rs", ["rust", "apple"]],
  ["apps/pwa/pnpm-lock.yaml", ["ts", "desktop", "e2e"]],
  ["apps/pwa/app/src/main.tsx", ["ts", "e2e"]],
  ["apps/pwa/packages/ui/src/button.tsx", ["ts", "e2e"]],
  ["apps/pwa/e2e/login.spec.ts", ["ts", "e2e"]],
  ["apps/landing/src/main.tsx", ["ts"]],
  ["apps/pwa/desktop/src-tauri/tauri.conf.json", ["desktop"]],
  ["apps/apple/App/Sources/App.swift", ["apple"]],
  ["worker/sandbox/src/sandbox/live.py", ["python", "e2e"]],
  ["e2e/go/broker_test.go", ["e2e"]],
  ["e2e/go/webstack/stack.go", ["e2e", "apple"]],
  ["e2e/apple/Tests/Chat/ChatTopEdgeTests.swift", ["apple"]],
  ["tools/lint/golangci.yml", ["ts", "go", "rust"]],
  ["tools/gen-icons/gen.mjs", ["ts", "proto"]],
  ["tools/package.json", ["ts", "proto"]],
  ["tools/affected/parts.sh", ["ts"]],
  ["tools/affected/apple-tests.sh", ["ts", "apple"]],
  ["tools/affected/apple-again.sh", ["ts", "apple"]],
  ["tools/affected/integration.sh", ["ts", "go"]],
  ["tools/release/changelog.mjs", ["ts"]],
  ["tools/structure/check.mjs", ["ts"]],
];

test("every row of the affected-lanes table selects its lanes, in the table's order", () => {
  const r = seeded();
  for (const [path, want] of TABLE) {
    r.write({ [path]: "x\n" });
    assert.deepEqual(lanes(r), want, path);
    r.remove(path.split("/")[0]);
  }
});

test("a path outside the table selects no lane", () => {
  const r = seeded();
  for (const path of [
    "docs/engineering/ci.md",
    "docs/product/interaction-contract.md",
    "broker/AGENTS.md",
    "apps/apple/README.md",
    "tools/AGENTS.md",
    "design/boards/inbox.html",
    ".github/workflows/release.yml",
    ".github/workflows/testflight.yml",
    ".github/CODEOWNERS",
    "LICENSE",
    "product.json",
    "worker/README.md",
    "apps/README.md",
    "volumes/x",
  ]) {
    r.write({ [path]: "x\n" });
    assert.deepEqual(lanes(r), [], path);
    r.remove(path.split("/")[0]);
  }
});

test("a nested mise.toml or a file that only looks like a table path does not select every lane", () => {
  const r = seeded();
  r.write({ "broker/mise.toml": "x\n" });
  assert.deepEqual(lanes(r), ["go", "e2e"]);
  r.remove("broker");
  r.write({ "docs/proto/x.md": "x\n", "protocol.md": "x\n", "designs.md": "x\n" });
  assert.deepEqual(lanes(r), []);
});

test("no change prints nothing and succeeds", () => {
  assert.deepEqual(lanes(seeded()), []);
});

test("several changed paths give each lane once, in first-seen order", () => {
  const r = seeded();
  r.write({
    "apps/landing/a.ts": "x\n",
    "apps/apple/a.swift": "x\n",
    "apps/pwa/app/b.ts": "x\n",
    "e2e/x": "x\n",
  });
  assert.deepEqual(lanes(r), ["apple", "ts", "e2e"]);
});

test("committed, modified and untracked changes all count, and an ignored file does not", () => {
  const r = seeded();
  r.write({ "worker/sandbox/a.py": "x\n", "apps/apple/a.swift": "x\n" });
  r.commit("second");
  assert.deepEqual(lanes(r), ["apple", "python", "e2e"], "committed since the first commit");

  r.write({ "ignored/proto/x": "x\n", "apps/apple/a.swift": "y\n" });
  assert.deepEqual(lanes(r, "HEAD"), ["apple"], "modified in the working tree");

  r.write({ "apps/landing/new.ts": "x\n" });
  assert.deepEqual(lanes(r, "HEAD"), ["apple", "ts"], "untracked");
});

test("the base is the argument, else origin/main, else the first commit", () => {
  const r = seeded();
  r.write({ "apps/apple/a.swift": "x\n" });
  r.commit("second");
  r.git("tag", "base");
  r.write({ "apps/landing/a.ts": "x\n" });
  r.commit("third");
  assert.deepEqual(lanes(r, "base"), ["ts"]);
  assert.deepEqual(lanes(r, "no-such-ref"), ["apple", "ts"]);
  assert.deepEqual(lanes(r), ["apple", "ts"]);

  r.git("update-ref", "refs/remotes/origin/main", "base");
  assert.deepEqual(lanes(r), ["ts"]);
});

test("a deleted file selects the lanes of the path it had", () => {
  const r = seeded();
  r.write({ "proto/a.proto": "x\n" });
  r.commit("second");
  r.remove("proto");
  assert.deepEqual(lanes(r, "HEAD"), ALL);
});

test("outside a git repository it fails instead of printing no lanes", () => {
  const r = repo();
  r.remove(".git");
  const out = r.run("bash", [SCRIPT]);
  assert.notEqual(out.code, 0);
  assert.equal(out.stdout, "");
});
