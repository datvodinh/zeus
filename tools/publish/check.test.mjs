import assert from "node:assert/strict";
import { chmodSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "publish/check.sh");
// Built at run time: written out, these would make the real check refuse this very file.
const TAILNET = ["broker.tail1234", "ts", "net"].join(".");
const HOME = ["", "Users", "alice", "code"].join("/");
const MAIL = ["someone", "gmail.com"].join("@");
const SESSION = ["https://claude.ai", "code", "session_01abc"].join("/");

function source(files = {}) {
  const r = repo({ LICENSE: "Apache\n", "broker/main.go": "package main\n" });
  for (const [path, text] of Object.entries(files)) {
    if (text === null) r.remove(path);
    else r.write({ [path]: text });
  }
  r.commit("first");
  return r;
}

// The secret scanner is the one outside tool: a stand-in on PATH answers for it, and without it PATH has none.
function check(r, { gitleaks = "0" } = {}) {
  const bin = tempDir();
  if (gitleaks !== "missing") {
    writeFileSync(join(bin, "gitleaks"), `#!/bin/sh\necho "scanned $1" >&2\nexit ${gitleaks}\n`);
    chmodSync(join(bin, "gitleaks"), 0o755);
  }
  return r.run("bash", [SCRIPT, "--history", join(r.dir, ".git")], { env: { PATH: `${bin}:/usr/bin:/bin` } });
}

function refuses(files, pattern, options) {
  const out = check(source(files), options);
  assert.equal(out.code, 1, out.out);
  assert.match(out.stderr, pattern);
  return out;
}

test("a clean repository passes, after scanning the tree and the history, and lists its authors", () => {
  const out = check(source());
  assert.equal(out.code, 0, out.out);
  assert.match(out.stderr, /scanned dir\n/);
  assert.match(out.stderr, /History: 1 commits on 1 refs\.\nscanned git\n/);
  assert.match(
    out.stderr,
    /Author and committer addresses that become public with the history:\n +2 test@example\.com\n/,
  );
  assert.match(out.stdout, /^Nothing to fix in the tree or the history\./);
});

test("a tailnet host, a real home folder, a personal address or a session link is listed and refused", () => {
  const out = refuses(
    { "docs/a.md": `https://${TAILNET}/app\ncd ${HOME}/repo\nmail ${MAIL}\n${SESSION}\n` },
    /== tailnet or private host\ndocs\/a\.md:1:/,
  );
  assert.match(out.stderr, /== home folder of a real user\ndocs\/a\.md:2:/);
  assert.match(out.stderr, /== personal mail address\ndocs\/a\.md:3:/);
  assert.match(out.stderr, /== private session link\ndocs\/a\.md:4:/);
  assert.match(out.stderr, /Not ready to publish/);
});

test("a placeholder home folder is fine, and so is a file git does not track", () => {
  const r = source({ "docs/a.md": "cd /Users/me/repo or /home/runner/work or /home/example/x\n" });
  r.write({ "notes.txt": `${MAIL}\n` });
  const out = check(r);
  assert.equal(out.code, 0, out.out);
});

test("a tree without a LICENSE is refused", () => {
  refuses({ LICENSE: null }, /== no LICENSE file/);
});

test("a finding of the secret scanner refuses, and so does a missing scanner", () => {
  refuses({}, /Not ready to publish/, { gitleaks: "1" });
  refuses({}, /gitleaks is not installed: run `mise install`, which pins it/, { gitleaks: "missing" });
});

test("the repository is left untouched", () => {
  const r = source({ "docs/a.md": `${MAIL}\n` });
  const before = r.git("rev-parse", "HEAD") + r.git("status", "--porcelain");
  check(r);
  assert.equal(r.git("rev-parse", "HEAD") + r.git("status", "--porcelain"), before);
});
