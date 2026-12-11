import assert from "node:assert/strict";
import { test } from "node:test";
import { BASE_ENV, envFile, RELEASED, run, stack, standIns } from "./standins.mjs";

const SCRIPT = "deploy/scripts/configure.sh";
const ARGS = ["--mode", "local", "--yes"];
const TAGS = ["server-v1.2.0", "server-v1.10.0", "server-v2.0.0-rc.1", "daemon-v9.0.0"];

const upAt = (calls) => calls.findIndex((c) => c.startsWith("docker compose up"));

test("a new stack runs the newest server release of its origin, its signatures checked before it starts", () => {
  const r = stack({ tags: TAGS });
  const s = standIns({ signed: RELEASED("1.10.0") });
  const out = run(r, SCRIPT, ARGS, s);
  assert.equal(out.code, 0, out.out);
  const env = envFile(r);
  assert.equal(env.IMAGE_REPO, "ghcr.io/owner/repo");
  assert.equal(env.BROKER_VERSION, "1.10.0");
  assert.equal(env.COMPOSE_FILE, "compose.yaml");
  const calls = s.calls();
  const verified = calls.findIndex((c) => c.startsWith("cosign verify") && c.endsWith("web:1.10.0"));
  assert.ok(verified >= 0 && verified < upAt(calls), calls.join("\n"));
});

test("refused: an image whose signature does not check starts nothing", () => {
  const r = stack({ tags: TAGS });
  const s = standIns({ signed: ["ghcr.io/owner/repo/broker:1.10.0"] });
  const out = run(r, SCRIPT, ARGS, s);
  assert.equal(out.code, 1, out.out);
  assert.match(out.stderr, /not the signed release: nothing was started/);
  assert.equal(upAt(s.calls()), -1);
});

test("with no release on the origin the stack builds its images from this checkout", () => {
  const r = stack({ tags: ["daemon-v1.0.0"] });
  const s = standIns();
  const out = run(r, SCRIPT, ARGS, s);
  assert.equal(out.code, 0, out.out);
  const env = envFile(r);
  assert.equal(env.BROKER_VERSION, "dev");
  assert.equal(env.COMPOSE_FILE, "compose.yaml:deploy/compose/build.yaml");
  assert.match(out.stdout, /builds its images from this checkout/);
  assert.ok(upAt(s.calls()) >= 0);
});

test("a checkout with no GitHub origin builds from itself and names no registry", () => {
  const r = stack({ origin: "https://git.example.com/team/app.git", tags: TAGS });
  const s = standIns();
  const out = run(r, SCRIPT, ARGS, s);
  assert.equal(out.code, 0, out.out);
  assert.equal(envFile(r).IMAGE_REPO, "local");
  assert.equal(envFile(r).BROKER_VERSION, "dev");
});

test("a .env from before released images keeps building from the checkout, and keeps its secrets", () => {
  const old = BASE_ENV.replace("IMAGE_REPO=ghcr.io/owner/repo\n", "").replace(
    "BROKER_VERSION=1.2.0",
    "BROKER_VERSION=dev",
  );
  const r = stack({ env: old, tags: TAGS });
  const s = standIns();
  const out = run(r, SCRIPT, [...ARGS, "--no-up"], s);
  assert.equal(out.code, 0, out.out);
  const env = envFile(r);
  assert.equal(env.BROKER_VERSION, "dev");
  assert.equal(env.COMPOSE_FILE, "compose.yaml:deploy/compose/build.yaml");
  assert.equal(env.IMAGE_REPO, "ghcr.io/owner/repo");
  assert.equal(env.POSTGRES_PASSWORD, "kept");
  const again = run(r, SCRIPT, [...ARGS, "--no-up"], s);
  assert.equal(again.code, 0, again.out);
  assert.equal(envFile(r).COMPOSE_FILE, "compose.yaml:deploy/compose/build.yaml", "added once");
});

test("a version set in .env is kept, not moved to the newest release", () => {
  const r = stack({ env: BASE_ENV, tags: TAGS });
  const s = standIns({ signed: RELEASED("1.2.0") });
  const out = run(r, SCRIPT, ARGS, s);
  assert.equal(out.code, 0, out.out);
  assert.equal(envFile(r).BROKER_VERSION, "1.2.0");
});
