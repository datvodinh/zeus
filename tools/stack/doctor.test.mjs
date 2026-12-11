import assert from "node:assert/strict";
import { test } from "node:test";
import { BASE_ENV, RELEASED, run, stack, standIns } from "./standins.mjs";

const SCRIPT = "deploy/scripts/doctor.sh";

function doctor(env, options) {
  const r = stack({ env });
  const s = standIns(options);
  return { r, ...run(r, SCRIPT, [], s) };
}

const section = (stdout, name) => stdout.split(`doctor: ${name}\n`)[1].split("doctor: ")[0];

test("doctor reports each released image's signature", () => {
  const out = doctor(BASE_ENV, { signed: RELEASED("1.2.0") });
  const images = section(out.stdout, "images");
  assert.match(images, /ok {4}ghcr\.io\/owner\/repo\/broker:1\.2\.0 is signed by/);
  assert.match(images, /ok {4}ghcr\.io\/owner\/repo\/web:1\.2\.0 is signed by/);
});

test("doctor fails an image that is not the signed release", () => {
  const out = doctor(BASE_ENV, { signed: ["ghcr.io/owner/repo/web:1.2.0"] });
  assert.equal(out.code, 1);
  assert.match(section(out.stdout, "images"), /FAIL {2}ghcr\.io\/owner\/repo\/broker:1\.2\.0: no signature/);
});

const WITH_BACKUP = BASE_ENV.replace(
  "COMPOSE_PROFILES=livekit,seaweedfs",
  "COMPOSE_PROFILES=seaweedfs,backup",
);

test("with the backup profile doctor checks the age key and the last run, and reminds to keep the keys apart", () => {
  const out = doctor(WITH_BACKUP, { signed: RELEASED("1.2.0", ["broker", "web", "backup"]) });
  const backups = section(out.stdout, "backups");
  assert.match(backups, /FAIL {2}BACKUP_AGE_RECIPIENT is not an age public key/);
  assert.match(backups, /WARN {2}the backup job has no OpenBao AppRole/);
  assert.match(backups, /WARN {2}no stack backup in the last 2 days \(last run: none\)/);
  assert.match(backups, /note {2}the backups hold no key: keep volumes\/openbao\/seal\/unseal\.key/);
  assert.doesNotMatch(out.stdout, /has no snapshot from the last 7 days/);
});

test("a recent good run and a key in .env pass", () => {
  const r = stack({ env: `${WITH_BACKUP}BACKUP_AGE_RECIPIENT=age1${"q".repeat(58)}\n` });
  r.write({
    "volumes/backup/last": "ok 20261211T030000Z\n",
    "volumes/backup/last-ok": "",
    "volumes/openbao/approle-backup/role-id": "role",
  });
  const out = run(
    r,
    "deploy/scripts/doctor.sh",
    [],
    standIns({ signed: RELEASED("1.2.0", ["broker", "web", "backup"]) }),
  );
  const backups = section(out.stdout, "backups");
  assert.match(backups, /ok {4}BACKUP_AGE_RECIPIENT is an age public key/);
  assert.match(backups, /ok {4}the backup job has its OpenBao AppRole/);
  assert.match(backups, /ok {4}a stack backup in the last 2 days \(last run: ok 20261211T030000Z\)/);
});
