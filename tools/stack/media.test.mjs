import assert from "node:assert/strict";
import { test } from "node:test";
import { BASE_ENV, envFile, RELEASED, run, stack, standIns } from "./standins.mjs";

const CONFIGURE = "deploy/scripts/configure.sh";
const DOMAIN = ["--mode", "domain", "--host", "agents.example.com", "--yes", "--no-up"];
const profiles = (env) => (env.COMPOSE_PROFILES ?? "").split(",").filter(Boolean);

test("TestMediaPortsOnADomain: configure turns the remote desktop on, with the domain's address and a token", () => {
  const r = stack();
  const s = standIns({ resolve: "203.0.113.7" });
  const out = run(r, CONFIGURE, DOMAIN, s);
  assert.equal(out.code, 0, out.out);
  const env = envFile(r);
  assert.equal(env.REMOTE_DESKTOP, "on");
  assert.equal(env.MEDIA_PUBLIC_IP, "203.0.113.7");
  assert.match(env.MEDIA_API_TOKEN, /^[0-9a-f]{48}$/);
  assert.ok(profiles(env).includes("media"), env.COMPOSE_PROFILES);
  const again = run(r, CONFIGURE, DOMAIN, s);
  assert.equal(again.code, 0, again.out);
  const after = envFile(r);
  assert.equal(profiles(after).filter((p) => p === "media").length, 1, after.COMPOSE_PROFILES);
  assert.equal(after.MEDIA_API_TOKEN, env.MEDIA_API_TOKEN, "the token is kept");
});

test("a domain with no address to find keeps the remote desktop off and says what to set", () => {
  const r = stack();
  const out = run(r, CONFIGURE, DOMAIN, standIns());
  assert.equal(out.code, 0, out.out);
  assert.ok(!profiles(envFile(r)).includes("media"));
  assert.match(out.stdout, /the remote desktop stays off until MEDIA_PUBLIC_IP is set/);
});

test("REMOTE_DESKTOP=off takes the media profile out on a domain", () => {
  const r = stack({
    env: "BROKER_HOST=agents.example.com\nCOMPOSE_PROFILES=seaweedfs,media\nREMOTE_DESKTOP=off\nMEDIA_PUBLIC_IP=203.0.113.7\n",
  });
  const out = run(r, CONFIGURE, ["--yes", "--no-up"], standIns({ resolve: "203.0.113.7" }));
  assert.equal(out.code, 0, out.out);
  assert.deepEqual(profiles(envFile(r)), ["seaweedfs"]);
});

test("TestNoMediaBehindATunnel: with no domain the remote desktop is off, and doctor says why", () => {
  const r = stack();
  const out = run(r, CONFIGURE, ["--mode", "local", "--yes", "--no-up"], standIns({ resolve: "127.0.0.1" }));
  assert.equal(out.code, 0, out.out);
  const env = envFile(r);
  assert.equal(env.REMOTE_DESKTOP, "off");
  assert.ok(!profiles(env).includes("media"));
  const doc = run(r, "deploy/scripts/doctor.sh", [], standIns({ signed: RELEASED("1.2.0") }));
  assert.match(
    doc.stdout,
    /note {2}the remote desktop is off: it needs a domain with UDP straight to this computer/,
  );
});

const WITH_MEDIA = `${BASE_ENV.replace("COMPOSE_PROFILES=livekit,seaweedfs", "COMPOSE_PROFILES=seaweedfs,media")}REMOTE_DESKTOP=on
MEDIA_PUBLIC_IP=203.0.113.7
MEDIA_API_TOKEN=t
`;
// The remote desktop's lines: doctor asks the broker for the first run next, which these stand-ins cannot answer.
const section = (stdout) =>
  stdout
    .split("doctor: remote desktop\n")[1]
    .split("\n")
    .filter((l) => !/first run|^doctor:/.test(l))
    .join("\n");

test("doctor reports each media port the probe reached", () => {
  const r = stack({ env: WITH_MEDIA });
  const probe =
    "ok the computers' port (QUIC) answers at the public address\nok the TURN port answers at the public address\nok the WebRTC port answers at the public address\n";
  const out = run(
    r,
    "deploy/scripts/doctor.sh",
    [],
    standIns({ signed: RELEASED("1.2.0"), probe, probeCode: 0 }),
  );
  const lines = section(out.stdout);
  assert.match(lines, /ok {4}the computers' port \(QUIC\) answers/);
  assert.match(lines, /ok {4}the WebRTC port answers/);
  assert.doesNotMatch(lines, /WARN/);
});

test("doctor names a media port that did not answer and what to open", () => {
  const r = stack({ env: WITH_MEDIA });
  const probe =
    "ok the computers' port (QUIC) answers at the public address\nFAIL the TURN port: no allocation on 203.0.113.7:3478 (UDP)\n";
  const out = run(
    r,
    "deploy/scripts/doctor.sh",
    [],
    standIns({ signed: RELEASED("1.2.0"), probe, probeCode: 1 }),
  );
  const lines = section(out.stdout);
  assert.match(lines, /WARN {2}the TURN port: no allocation on 203\.0\.113\.7:3478/);
  assert.match(lines, /WARN {2}open UDP 4443, 4444 and 3478 to 203\.0\.113\.7 in the firewall/);
});
