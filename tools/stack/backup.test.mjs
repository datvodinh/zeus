import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(dirname(TOOLS), "deploy/backup/backup.sh");
const RECIPIENT = `age1${"q".repeat(58)}`;
const SECRET = "s3-secret-key";

// pg_dump, age, date and curl are stand-ins: curl is the bucket and OpenBao in one, a folder for each key. The real
// job ran against the stack's SeaweedFS, Postgres and OpenBao in a throwaway compose project (test checklist T.17).
const CURL = `#!/usr/bin/env node
const fs = require("node:fs");
const path = require("node:path");
const args = process.argv.slice(2);
const dir = process.env.FAKE_BUCKET;
fs.appendFileSync(process.env.FAKE_LOG, JSON.stringify(args) + "\\n");
const val = (flag) => { const i = args.indexOf(flag); return i < 0 ? undefined : args[i + 1]; };
const url = args.find((a) => a.startsWith("http"));
const fail = () => process.exit(22);
if (url.includes("/v1/auth/approle/login")) {
  if (process.env.FAKE_BAO_DENY) fail();
  process.stdout.write('{"auth":{"client_token":"tok"}}');
  process.exit(0);
}
if (url.includes("/v1/sys/storage/raft/snapshot")) { process.stdout.write("SNAPSHOT"); process.exit(0); }
const u = new URL(url);
const key = decodeURIComponent(u.pathname.split("/").slice(2).join("/"));
const file = (k) => path.join(dir, encodeURIComponent(k));
if (u.searchParams.get("list-type") === "2") {
  const prefix = u.searchParams.get("prefix");
  const keys = fs.readdirSync(dir).map(decodeURIComponent).filter((k) => k.startsWith(prefix)).sort();
  process.stdout.write("<ListBucketResult>" + keys.map((k) => "<Contents><Key>" + k + "</Key></Contents>").join("") + "</ListBucketResult>");
} else if (val("-T")) {
  if (process.env.FAKE_FAIL_PUT && key.includes(process.env.FAKE_FAIL_PUT)) fail();
  fs.copyFileSync(val("-T"), file(key));
} else if (val("-X") === "DELETE") {
  fs.rmSync(file(key));
} else if (val("-o")) {
  if (!fs.existsSync(file(key))) fail();
  if (process.env.FAKE_CORRUPT) fs.writeFileSync(val("-o"), "other bytes");
  else fs.copyFileSync(file(key), val("-o"));
}
`;

function job({ args = ["once"], env = {}, old = 0, clock = "02:59:00" } = {}) {
  const bin = tempDir();
  const bucket = tempDir();
  const status = tempDir();
  const approle = tempDir();
  const log = join(bin, "curl.log");
  writeFileSync(join(approle, "role-id"), "role");
  writeFileSync(join(approle, "secret-id"), "secret");
  const tool = (name, body) => {
    writeFileSync(join(bin, name), body);
    chmodSync(join(bin, name), 0o755);
  };
  tool("curl", CURL);
  tool("pg_dump", '#!/bin/sh\nprintf "PGDMP dump"\n');
  tool(
    "age",
    '#!/bin/sh\n[ "$1" = -r ] || exit 1\nprintf "age-encryption.org/v1\\n-> X25519 %s\\n" "$2"\ncat\n',
  );
  tool(
    "date",
    `#!/bin/sh\ncase "$*" in *%H:%M:%S*) echo ${clock} ;; *%Y*) echo 20261211T030000Z ;; *) echo UTC ;; esac\n`,
  );
  for (let i = 0; i < old; i++) {
    for (const kind of ["postgres", "openbao"]) {
      const day = String(i + 1).padStart(2, "0");
      writeFileSync(
        join(bucket, encodeURIComponent(`stack-backups/${kind}-202611${day}T030000Z.age`)),
        "old",
      );
    }
  }
  const r = spawnSync("bash", [SCRIPT, ...args], {
    encoding: "utf8",
    env: {
      PATH: `${bin}:${dirname(process.execPath)}:/usr/bin:/bin`,
      FAKE_BUCKET: bucket,
      FAKE_LOG: log,
      BACKUP_AGE_RECIPIENT: RECIPIENT,
      BACKUP_STATUS_DIR: status,
      BACKUP_APPROLE_DIR: approle,
      BAO_ADDR: "http://openbao:8200",
      S3_ENDPOINT: "http://seaweedfs:8333",
      S3_BUCKET: "broker",
      S3_ACCESS_KEY: "s3-access",
      S3_SECRET_KEY: SECRET,
      ...env,
    },
  });
  const keys = readdirSync(bucket).map(decodeURIComponent).toSorted();
  const read = (key) => readFileSync(join(bucket, encodeURIComponent(key)), "utf8");
  const calls = existsSync(log) ? readFileSync(log, "utf8").trim().split("\n").map(JSON.parse) : [];
  const last = existsSync(join(status, "last")) ? readFileSync(join(status, "last"), "utf8") : "";
  return {
    code: r.status,
    out: r.stdout + r.stderr,
    keys,
    read,
    calls,
    last,
    ok: existsSync(join(status, "last-ok")),
  };
}

const of = (keys, kind) => keys.filter((k) => k.startsWith(`stack-backups/${kind}-`));

test("one run puts an encrypted dump and snapshot in the bucket and marks the status", () => {
  const out = job();
  assert.equal(out.code, 0, out.out);
  assert.deepEqual(out.keys, [
    "stack-backups/openbao-20261211T030000Z.age",
    "stack-backups/postgres-20261211T030000Z.age",
  ]);
  assert.match(
    out.read("stack-backups/postgres-20261211T030000Z.age"),
    /^age-encryption\.org\/v1\n-> X25519 age1q+\nPGDMP dump$/,
  );
  assert.match(
    out.read("stack-backups/openbao-20261211T030000Z.age"),
    /^age-encryption\.org\/v1\n.*\nSNAPSHOT$/,
  );
  assert.equal(out.last, "ok 20261211T030000Z\n");
  assert.ok(out.ok);
  assert.ok(
    out.calls.every((c) => !c.join(" ").includes(SECRET) && !c.join(" ").includes("secret")),
    "keys stay off the command line",
  );
});

test("the newest BACKUP_KEEP of each kind are kept, the new one among them", () => {
  const out = job({ old: 15 });
  assert.equal(out.code, 0, out.out);
  for (const kind of ["postgres", "openbao"]) {
    const kept = of(out.keys, kind);
    assert.equal(kept.length, 14);
    assert.equal(kept.at(-1), `stack-backups/${kind}-20261211T030000Z.age`);
    assert.equal(kept[0], `stack-backups/${kind}-20261103T030000Z.age`);
  }
  const fewer = job({ old: 5, env: { BACKUP_KEEP: "2" } });
  assert.equal(fewer.code, 0, fewer.out);
  assert.deepEqual(of(fewer.keys, "postgres"), [
    "stack-backups/postgres-20261105T030000Z.age",
    "stack-backups/postgres-20261211T030000Z.age",
  ]);
});

test("a backup that does not read back the same removes nothing", () => {
  const out = job({ old: 15, env: { FAKE_CORRUPT: "1" } });
  assert.equal(out.code, 1, out.out);
  assert.equal(of(out.keys, "postgres").length, 16);
  assert.equal(of(out.keys, "openbao").length, 16);
  assert.equal(out.calls.filter((c) => c.includes("DELETE")).length, 0);
  assert.match(out.last, /^failed 20261211T030000Z: postgres openbao/);
  assert.equal(out.ok, false);
  assert.match(out.out, /reads back different bytes/);
});

test("a kind that fails keeps all of its backups; the other is still written and pruned", () => {
  const out = job({ old: 15, env: { FAKE_BAO_DENY: "1" } });
  assert.equal(out.code, 1, out.out);
  assert.equal(of(out.keys, "openbao").length, 15);
  assert.ok(!out.keys.includes("stack-backups/openbao-20261211T030000Z.age"));
  assert.equal(of(out.keys, "postgres").length, 14);
  assert.match(out.last, /^failed 20261211T030000Z: openbao\n$/);
  const put = job({ old: 15, env: { FAKE_FAIL_PUT: "postgres" } });
  assert.equal(put.code, 1, put.out);
  assert.equal(of(put.keys, "postgres").length, 15);
  assert.equal(of(put.keys, "openbao").length, 14);
});

test("refused: no age key, or settings that are not numbers", () => {
  for (const [env, message] of [
    [{ BACKUP_AGE_RECIPIENT: "" }, /BACKUP_AGE_RECIPIENT is not an age public key/],
    [{ BACKUP_AGE_RECIPIENT: "ssh-ed25519 AAAA" }, /BACKUP_AGE_RECIPIENT is not an age public key/],
    [{ BACKUP_KEEP: "0" }, /BACKUP_KEEP is a number/],
    [{ BACKUP_KEEP: "ten" }, /BACKUP_KEEP is a number/],
    [{ BACKUP_HOUR: "24" }, /BACKUP_HOUR is an hour from 0 to 23/],
  ]) {
    const out = job({ env, old: 3 });
    assert.equal(out.code, 2, out.out);
    assert.match(out.out, message);
    assert.equal(out.calls.length, 0);
    assert.equal(out.keys.length, 6);
  }
});

const at = (clock, hour = "3") => job({ args: ["next"], clock, env: { BACKUP_HOUR: hour } }).out.trim();

test("the daily run waits for BACKUP_HOUR by the server's clock", () => {
  assert.equal(at("02:59:00"), "60");
  assert.equal(at("03:00:00"), "0");
  assert.equal(at("03:00:01"), "86399");
  assert.equal(at("23:30:00", "0"), "1800");
  assert.equal(at("08:09:10", "8"), String(86400 - 550));
});
