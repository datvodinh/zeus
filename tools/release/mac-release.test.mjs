import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  chmodSync,
  existsSync,
  lstatSync,
  mkdirSync,
  readFileSync,
  readlinkSync,
  writeFileSync,
} from "node:fs";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { TOOLS, tempDir } from "../testkit/fixture.mjs";

const ROOT = dirname(TOOLS);
const SCRIPT = join(ROOT, "apps/apple/mac-release.sh");
const NAME = JSON.parse(readFileSync(join(ROOT, "product.json"), "utf8")).displayName;
const MAC = process.platform === "darwin";

// The signing, notary and Xcode tools are stand-ins that log each call; the real signed run needs the Developer ID
// certificate and the App Store Connect key (release.yml), and the DMG itself is made for real on a Mac.
function standIns(names, { notary = "Accepted" } = {}) {
  const bin = tempDir();
  const log = join(bin, "calls.log");
  const bodies = {
    xcrun: `[ "$1" = notarytool ] && echo "  status: ${notary}"\nexit 0`,
    ditto: 'for last; do :; done\nmkdir -p "$(dirname "$last")" && echo zip >"$last"',
    hdiutil: 'for last; do :; done\necho dmg >"$last"',
    codesign: "exit 0",
    xcodebuild: "exit 0",
    spctl: "exit 0",
  };
  for (const name of names) {
    writeFileSync(join(bin, name), `#!/bin/sh\necho "${name} $*" >>"${log}"\n${bodies[name]}\n`);
    chmodSync(join(bin, name), 0o755);
  }
  return { bin, calls: () => (existsSync(log) ? readFileSync(log, "utf8").trim().split("\n") : []) };
}

function release(args, env, s) {
  const r = spawnSync("bash", [SCRIPT, ...args], {
    encoding: "utf8",
    env: { PATH: `${s.bin}:/usr/bin:/bin:/usr/sbin:/sbin`, HOME: tempDir(), ...env },
  });
  return { code: r.status, stdout: r.stdout, out: r.stdout + r.stderr };
}

function fakeApp() {
  const app = join(tempDir(), "App.app");
  mkdirSync(join(app, "Contents/MacOS"), { recursive: true });
  writeFileSync(join(app, "Contents/Info.plist"), "<plist/>\n");
  writeFileSync(join(app, "Contents/MacOS/App"), "#!/bin/sh\n");
  return app;
}

test("the DMG holds the app under the product's name beside a link to Applications", {
  skip: !MAC && "hdiutil is macOS only",
}, () => {
  const dest = join(tempDir(), "out", "App.dmg");
  const out = release(["dmg", fakeApp(), dest], { SIGN_IDENTITY: "" }, standIns([]));
  assert.equal(out.code, 0, out.out);
  assert.match(out.out, /not signed: SIGN_IDENTITY is empty/);
  assert.equal(out.stdout.trim(), dest);
  const mount = tempDir();
  const attach = spawnSync("hdiutil", ["attach", "-nobrowse", "-readonly", "-mountpoint", mount, dest], {
    encoding: "utf8",
  });
  assert.equal(attach.status, 0, attach.stderr);
  try {
    assert.ok(existsSync(join(mount, `${NAME}.app/Contents/Info.plist`)));
    assert.ok(lstatSync(join(mount, "Applications")).isSymbolicLink());
    assert.equal(readlinkSync(join(mount, "Applications")), "/Applications");
  } finally {
    spawnSync("hdiutil", ["detach", mount, "-quiet"]);
  }
});

test("the DMG is signed with the Developer ID from the release's keychain", () => {
  const s = standIns(["ditto", "hdiutil", "codesign"]);
  const dest = join(tempDir(), "App.dmg");
  const out = release(["dmg", fakeApp(), dest], { KEYCHAIN: "/tmp/build.keychain" }, s);
  assert.equal(out.code, 0, out.out);
  assert.ok(
    s
      .calls()
      .includes(
        `codesign --sign Developer ID Application --timestamp --keychain /tmp/build.keychain ${dest}`,
      ),
  );
});

test("notarize zips an app, waits for Apple and staples only an accepted one", () => {
  const env = { ASC_KEY_PATH: "/k/AuthKey.p8", ASC_KEY_ID: "KEY", ASC_ISSUER_ID: "ISS" };
  const app = fakeApp();
  let s = standIns(["xcrun", "ditto"]);
  let out = release(["notarize", app], env, s);
  assert.equal(out.code, 0, out.out);
  const calls = s.calls();
  assert.ok(calls.some((c) => c.startsWith(`ditto -c -k --keepParent ${app} `)));
  assert.ok(
    calls.some((c) =>
      /^xcrun notarytool submit \S+App\.app\.zip --key \/k\/AuthKey\.p8 --key-id KEY --issuer ISS --wait/.test(
        c,
      ),
    ),
  );
  assert.equal(calls.at(-1), `xcrun stapler staple ${app}`);

  s = standIns(["xcrun", "ditto"], { notary: "Invalid" });
  out = release(["notarize", app], env, s);
  assert.equal(out.code, 1);
  assert.match(out.out, /did not accept/);
  assert.equal(s.calls().filter((c) => c.includes("stapler")).length, 0);
});

test("refused: notarizing without the App Store Connect key, or a release without the team, builds nothing", () => {
  const s = standIns(["xcrun", "ditto", "xcodebuild", "hdiutil", "codesign", "spctl"]);
  let out = release(["notarize", fakeApp()], {}, s);
  assert.equal(out.code, 1);
  assert.match(out.out, /set ASC_KEY_PATH/);
  out = release(["all"], { ASC_KEY_PATH: "/k", ASC_KEY_ID: "K", ASC_ISSUER_ID: "I" }, s);
  assert.equal(out.code, 1);
  assert.match(out.out, /set APPLE_TEAM_ID/);
  out = release(["dmg", join(tempDir(), "None.app"), join(tempDir(), "x.dmg")], {}, s);
  assert.match(out.out, /no app at/);
  assert.deepEqual(s.calls(), []);
});
