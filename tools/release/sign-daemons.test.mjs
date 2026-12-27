import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { chmodSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "release/sign-daemons.sh");

// gh and go are stand-ins that write each call to a log: the download is one daemon with its checksum, and signing
// itself is tested end to end with the real program (e2e/go/fleet).
function sign(args, { checksum, key = true } = {}) {
  const bin = tempDir();
  const log = join(bin, "calls.log");
  const sum = checksum ?? createHash("sha256").update("ELF").digest("hex");
  const tool = (name, body) => {
    writeFileSync(join(bin, name), `#!/bin/sh\necho "${name} $*" >>"${log}"\n${body}\n`);
    chmodSync(join(bin, name), 0o755);
  };
  tool(
    "gh",
    `case "$2" in
  view) echo v1.4.0 ;;
  download) printf ELF >"$5/daemon-linux-amd64"; echo "${sum}  daemon-linux-amd64" >"$5/checksums.txt" ;;
esac`,
  );
  tool("go", "exit 0");
  const keyFile = join(bin, "release.key");
  writeFileSync(keyFile, "seed");
  const r = spawnSync("sh", [SCRIPT, ...args], {
    env: { PATH: `${bin}:/usr/bin:/bin`, ...(key ? { RELEASE_SIGNING_KEY: keyFile } : {}) },
    encoding: "utf8",
  });
  const calls = existsSync(log) ? readFileSync(log, "utf8") : "";
  return { code: r.status, out: r.stdout + r.stderr, calls };
}

test("the newest version is signed, and only its manifest and signature are uploaded", () => {
  const r = sign([]);
  assert.equal(r.code, 0, r.out);
  assert.match(r.calls, /^go run \.\/cmd\/release sign -key \S+release\.key -version 1\.4\.0 /m);
  assert.match(r.calls, /^gh release upload v1\.4\.0 \S+\/release\.json \S+\/release\.json\.sig --clobber$/m);
});

test("a named version is signed", () => {
  const r = sign(["v1.3.0"]);
  assert.equal(r.code, 0, r.out);
  assert.match(r.calls, /^gh release download v1\.3\.0 /m);
});

test("daemons that do not match their checksums are not signed", () => {
  const r = sign([], { checksum: "0".repeat(64) });
  assert.equal(r.code, 1);
  assert.match(r.out, /do not match their checksums/);
  assert.doesNotMatch(r.calls, /^go |upload/m);
});

test("without a key, or for what is no version, nothing is downloaded", () => {
  assert.match(sign([], { key: false }).out, /set RELEASE_SIGNING_KEY/);
  const r = sign(["main"]);
  assert.match(r.out, /main is not a version/);
  assert.equal(r.calls, "");
});
