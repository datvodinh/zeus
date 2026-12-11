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
