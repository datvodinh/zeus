import assert from "node:assert/strict";
import { chmodSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "publish/snapshot.sh");
const AUTHOR = {
  PUBLIC_AUTHOR_NAME: "Public Name",
  PUBLIC_AUTHOR_EMAIL: "1+public@users.noreply.github.com",
};
// Built at run time: written out, these would make the real snapshot refuse this very file.
const TAILNET = ["broker.tail1234", "ts", "net"].join(".");
const HOME = ["", "Users", "alice", "code"].join("/");
const MAIL = ["someone", "gmail.com"].join("@");
const KEY = ["-----BEGIN RSA", "PRIVATE KEY-----"].join(" ");

function source(files = {}) {
  const r = repo({
    LICENSE: "MIT\n",
    "apps/apple/Project.swift": `let hosts = Environment.brokerHosts.getString(default: "${TAILNET}")\nlet name = "App"\n`,
    "docs/product/interaction-contract.md": "# Contract\n\nDat decided this. It is Dat's call, not Data's.\n",
    "broker/main.go": "package main\n",
  });
  for (const [path, text] of Object.entries(files)) {
    if (text === null) r.remove(path);
    else r.write({ [path]: text });
  }
  r.commit("first");
  return r;
}

// The secret scanner is the one outside tool: a stand-in on PATH answers for it, and without it PATH has none.
function snapshot(r, { gitleaks = "0", env = AUTHOR, args } = {}) {
  const bin = tempDir();
  if (gitleaks !== "missing") {
    writeFileSync(join(bin, "gitleaks"), `#!/bin/sh\necho "scanned $*" >&2\nexit ${gitleaks}\n`);
    chmodSync(join(bin, "gitleaks"), 0o755);
  }
  const out = join(tempDir(), "public");
  const run = r.run("bash", [SCRIPT, ...(args ?? [out])], { env: { ...env, PATH: `${bin}:/usr/bin:/bin` } });
  return { ...run, dir: out, read: (path) => readFileSync(join(out, path), "utf8") };
}

function refuses(files, pattern, options) {
  const r = source(files);
  const out = snapshot(r, options);
  assert.equal(out.code, 1, out.out);
  assert.match(out.stderr, pattern);
  assert.match(out.stderr, /Snapshot refused\. Fix the lines above on main/);
  assert.equal(existsSync(join(out.dir, ".git")), false, "a refused snapshot is never committed");
  return out;
}

test("a clean tree becomes one commit by the public identity, with no history", () => {
  const r = source();
  r.write({ "broker/second.go": "package main\n" });
  r.commit("second");
  const out = snapshot(r);
  assert.equal(out.code, 0, out.out);
  const short = r.git("rev-parse", "--short", "HEAD").trim();
  assert.match(
    out.stdout,
    new RegExp(`^Snapshot of ${short} is ready in .*/public: 5 files, one commit\\.\\nNothing was pushed\\.`),
  );

  const log = r.run("git", ["log", "--format=%an <%ae> %cn <%ce> %s"], { cwd: out.dir }).stdout;
  assert.equal(
    log,
    "Public Name <1+public@users.noreply.github.com> Public Name <1+public@users.noreply.github.com> Initial public release\n",
  );
  const tracked = r.run("git", ["ls-files"], { cwd: out.dir }).stdout.split("\n").filter(Boolean);
  assert.deepEqual(tracked, [
    "LICENSE",
    "apps/apple/Project.swift",
    "broker/main.go",
    "broker/second.go",
    "docs/product/interaction-contract.md",
  ]);
  assert.equal(r.run("git", ["status", "--porcelain"], { cwd: out.dir }).stdout, "");
});

test("owner-only values leave the tree: the broker host and the owner's name", () => {
  const out = snapshot(source());
  assert.equal(out.code, 0, out.out);
  assert.equal(
    out.read("apps/apple/Project.swift"),
    'let hosts = Environment.brokerHosts.getString(default: "")\nlet name = "App"\n',
  );
  assert.equal(
    out.read("docs/product/interaction-contract.md"),
    "# Contract\n\nthe owner decided this. It is the owner's call, not Data's.\n",
  );
});

test("only what is committed is published, and the named commit when one is given", () => {
  const r = source();
  r.git("tag", "v1");
  r.write({ "broker/later.go": "package main\n" });
  r.commit("second");
  r.write({ "broker/draft.go": "package main\n", "broker/main.go": "package main // edited\n" });

  const head = snapshot(r);
  assert.equal(head.code, 0, head.out);
  assert.equal(existsSync(join(head.dir, "broker/later.go")), true);
  assert.equal(existsSync(join(head.dir, "broker/draft.go")), false);
  assert.equal(head.read("broker/main.go"), "package main\n");

  const dir = join(tempDir(), "public");
  const old = snapshot(r, { args: [dir, "v1"] });
  assert.equal(old.code, 0, old.out);
  assert.equal(existsSync(join(dir, "broker/later.go")), false);
});

test("the source repository is left untouched", () => {
  const r = source();
  const before = r.git("rev-parse", "HEAD") + r.git("status", "--porcelain");
  assert.equal(snapshot(r).code, 0);
  assert.equal(r.git("rev-parse", "HEAD") + r.git("status", "--porcelain"), before);
});

test("a tailnet host left in the tree refuses the snapshot and shows the line", () => {
  const out = refuses({ "docs/setup.md": `Open https://${TAILNET}/app\n` }, /== tailnet or private host/);
  assert.ok(out.stderr.includes(`./docs/setup.md:1:${TAILNET.split(".").slice(1).join(".")}\n`));
});

test("a real person's home folder refuses the snapshot, a placeholder's does not", () => {
  refuses({ "docs/setup.md": `cd ${HOME}/repo\n` }, /== home folder of a real user/);
  const ok = snapshot(
    source({ "docs/setup.md": "cd /Users/me/repo or /home/runner/work or /home/example/x\n" }),
  );
  assert.equal(ok.code, 0, ok.out);
});

test("a personal mail address or a private key refuses the snapshot", () => {
  refuses({ "docs/who.md": `Write to ${MAIL}\n` }, /== personal mail address/);
  refuses({ "deploy/key.txt": `${KEY}\nabc\n` }, /== private key/);
});

test("every finding is listed before the snapshot is refused, not just the first", () => {
  const out = refuses({ "docs/a.md": `${MAIL} ${HOME}/x\n`, LICENSE: null }, /== no LICENSE file/);
  assert.match(out.stderr, /== home folder of a real user/);
  assert.match(out.stderr, /== personal mail address/);
});

test("a tree without a LICENSE is refused", () => {
  refuses({ LICENSE: null }, /== no LICENSE file/);
});

test("a finding of the secret scanner refuses the snapshot, and so does a missing scanner", () => {
  refuses({}, /scanned dir --no-banner --redact --config tools\/publish\/gitleaks\.toml \./, {
    gitleaks: "1",
  });
  refuses({}, /gitleaks is not installed: run `mise install`, which pins it/, { gitleaks: "missing" });
});

test("the folder and the public identity are required before anything is written", () => {
  const r = source();
  const cases = [
    [{ args: [] }, /usage: snapshot\.sh <new-folder> \[commit\]/],
    [{ env: { PUBLIC_AUTHOR_EMAIL: AUTHOR.PUBLIC_AUTHOR_EMAIL } }, /set PUBLIC_AUTHOR_NAME/],
    [{ env: { PUBLIC_AUTHOR_NAME: "Public Name" } }, /set PUBLIC_AUTHOR_EMAIL/],
    [{ env: { ...AUTHOR, PUBLIC_AUTHOR_EMAIL: "me@example.com" } }, /must be a GitHub noreply address/],
    [
      { env: { ...AUTHOR, PUBLIC_AUTHOR_EMAIL: "x@users.noreply.github.com.evil.io" } },
      /must be a GitHub noreply address/,
    ],
  ];
  for (const [options, pattern] of cases) {
    const out = snapshot(r, options);
    assert.notEqual(out.code, 0, out.out);
    assert.match(out.stderr, pattern);
    assert.equal(existsSync(out.dir), false);
  }
});

test("an existing folder is never written into", () => {
  const r = source();
  const dir = tempDir();
  const out = snapshot(r, { args: [dir] });
  assert.equal(out.code, 1);
  assert.match(out.stderr, /already exists/);
  assert.equal(existsSync(join(dir, "LICENSE")), false);
});

test("a commit that does not exist fails without a commit in the new folder", () => {
  const r = source();
  const dir = join(tempDir(), "public");
  const out = snapshot(r, { args: [dir, "no-such-ref"] });
  assert.notEqual(out.code, 0);
  assert.equal(existsSync(join(dir, ".git")), false);
});
