import assert from "node:assert/strict";
import { test } from "node:test";
import { BASE_ENV, RELEASED, run, stack, standIns } from "./standins.mjs";

const SCRIPT = "deploy/scripts/verify-images.sh";
const IDENTITY = String.raw`(?i)^https://github\.com/owner/repo/\.github/workflows/release\.yml@refs/heads/main$`;

function verify(env, options) {
  const r = stack({ env });
  const s = standIns(options);
  const out = run(r, SCRIPT, [], s);
  return { ...out, calls: s.calls().filter((c) => c.startsWith("cosign")) };
}

test("released images signed by this repository's release.yml from main pass", () => {
  const out = verify(BASE_ENV, { signed: RELEASED("1.2.0") });
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /ok {4}ghcr\.io\/owner\/repo\/broker:1\.2\.0 is signed by/);
  assert.match(out.stdout, /ok {4}ghcr\.io\/owner\/repo\/web:1\.2\.0 is signed by/);
  assert.equal(out.calls.length, 2);
  for (const call of out.calls) {
    assert.ok(
      call.includes(
        `--certificate-identity-regexp ${IDENTITY} --certificate-oidc-issuer https://token.actions.githubusercontent.com`,
      ),
      call,
    );
  }
});

test("refused: an image with no signature from the release fails and names it", () => {
  const out = verify(BASE_ENV, { signed: ["ghcr.io/owner/repo/broker:1.2.0"] });
  assert.equal(out.code, 1, out.out);
  assert.match(
    out.stdout,
    /FAIL {2}ghcr\.io\/owner\/repo\/web:1\.2\.0: no signature from .*no matching signatures/,
  );
});

test("the backup profile adds its image", () => {
  const env = BASE_ENV.replace("COMPOSE_PROFILES=livekit,seaweedfs", "COMPOSE_PROFILES=seaweedfs,backup");
  const out = verify(env, { signed: RELEASED("1.2.0", ["broker", "web", "backup"]) });
  assert.equal(out.code, 0, out.out);
  assert.equal(out.calls.length, 3);
  assert.match(out.calls[2], /ghcr\.io\/owner\/repo\/backup:1\.2\.0$/);
});

test("IMAGE_KEY checks against that key instead", () => {
  const out = verify(`${BASE_ENV}IMAGE_KEY=/keys/cosign.pub\n`, { signed: RELEASED("1.2.0") });
  assert.equal(out.code, 0, out.out);
  assert.match(
    out.calls[0],
    /^cosign verify --key \/keys\/cosign\.pub ghcr\.io\/owner\/repo\/broker:1\.2\.0$/,
  );
});

test("images built from this checkout have nothing to check", () => {
  const out = verify(
    BASE_ENV.replace("COMPOSE_FILE=compose.yaml", "COMPOSE_FILE=compose.yaml:deploy/compose/build.yaml"),
  );
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /built from this checkout/);
  assert.deepEqual(out.calls, []);
});

test("refused: dev without the build file, another registry with no signer, or no cosign", () => {
  let out = verify(BASE_ENV.replace("BROKER_VERSION=1.2.0", "BROKER_VERSION=dev"));
  assert.equal(out.code, 1);
  assert.match(out.stdout, /name no release .*run mise run configure/);
  out = verify(BASE_ENV.replace("IMAGE_REPO=ghcr.io/owner/repo", "IMAGE_REPO=registry.example.com/app"));
  assert.equal(out.code, 1);
  assert.match(out.stdout, /set IMAGE_SIGNER .* or IMAGE_KEY/);
  assert.deepEqual(out.calls, []);
  out = verify(BASE_ENV, { cosign: false });
  assert.equal(out.code, 1);
  assert.match(out.stdout, /cosign is missing: run this through mise/);
});
