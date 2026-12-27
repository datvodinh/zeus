import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "release/images.sh");
const DIGEST = `sha256:${"a".repeat(64)}`;

// ko, docker, cosign and syft are stand-ins that write each call to a log; the real builds are in the
// test checklist (T.10), and a real push needs the registry's token.
function standIns({ cosign = 0, docker = 0 } = {}) {
  const bin = tempDir();
  const log = join(bin, "calls.log");
  const tool = (name, body) => {
    writeFileSync(join(bin, name), `#!/bin/sh\necho "${name} $*" >>"${log}"\n${body}\n`);
    chmodSync(join(bin, name), 0o755);
  };
  tool(
    "ko",
    `while [ $# -gt 0 ]; do
  case "$1" in
    --image-refs) echo "$KO_DOCKER_REPO@${DIGEST}" >"$2" ;;
    --tarball) echo tar >"$2" ;;
  esac
  shift
done
echo "ko env VERSION=$VERSION RELEASE_KEY=$RELEASE_KEY RELEASE_URL=$RELEASE_URL config=$KO_CONFIG_PATH" >>"${log}"`,
  );
  tool(
    "docker",
    `[ "$1" = version ] && echo arm64
[ "$1 $2" = "buildx inspect" ] && exit 1
while [ $# -gt 0 ]; do
  [ "$1" = --metadata-file ] && printf '{\\n  "containerimage.digest": "${DIGEST}"\\n}\\n' >"$2"
  [ "$1" = build ] && failing=${docker}
  shift
done
exit \${failing:-0}`,
  );
  tool("cosign", `exit ${cosign}`);
  tool("syft", "exit 0");
  return { bin, calls: () => (existsSync(log) ? readFileSync(log, "utf8").trim().split("\n") : []) };
}

function images(env, options) {
  const s = standIns(options);
  const r = spawnSync("sh", [SCRIPT], {
    env: { PATH: `${s.bin}:/usr/bin:/bin`, IMAGE_REPO: "ghcr.io/owner/repo", AGAIN_WAIT: "0", ...env },
    encoding: "utf8",
  });
  return { code: r.status, stdout: r.stdout, out: r.stdout + r.stderr, calls: s.calls() };
}

test("without PUSH every image is built for this computer and loaded, and nothing is pushed or signed", () => {
  const out = images({ VERSION: "1.2.0", RELEASE_KEY: "pub", RELEASE_URL: "https://x/v{version}" });
  assert.equal(out.code, 0, out.out);
  const ko = out.calls.find((c) => c.startsWith("ko build"));
  assert.match(ko, /--push=false --tarball /);
  assert.match(ko, /--platform=linux\/arm64 /);
  assert.ok(
    out.calls.includes(
      `ko env VERSION=1.2.0 RELEASE_KEY=pub RELEASE_URL=https://x/v{version} config=${join(dirname(TOOLS), "deploy/docker/broker.ko.yaml")}`,
    ),
  );
  assert.ok(out.calls.some((c) => c.startsWith("docker load -i ")));
  assert.ok(
    out.calls.some((c) =>
      /^docker build -f .*deploy\/docker\/web\.Dockerfile -t ghcr\.io\/owner\/repo\/web:1\.2\.0 /.test(c),
    ),
  );
  assert.equal(
    out.calls.filter((c) => /^(cosign|syft)|--push/.test(c) && !/--push=false/.test(c)).length,
    0,
    out.calls.join("\n"),
  );
  assert.equal(
    out.stdout,
    "broker ghcr.io/owner/repo/broker:1.2.0\nweb ghcr.io/owner/repo/web:1.2.0\nbackup ghcr.io/owner/repo/backup:1.2.0\n",
  );
});

test("PUSH signs and attests each pushed digest, never a tag", () => {
  const out = images({ VERSION: "1.2.0", PUSH: "1" });
  assert.equal(out.code, 0, out.out);
  for (const name of ["broker", "web", "backup"]) {
    const ref = `ghcr.io/owner/repo/${name}@${DIGEST}`;
    assert.ok(out.calls.includes(`cosign sign --yes ${ref}`), out.calls.join("\n"));
    assert.ok(
      out.calls.includes(
        `syft scan registry:${ref} -o spdx-json=${out.calls.find((c) => c.startsWith("syft")).split("spdx-json=")[1]}`,
      ),
    );
    assert.ok(
      out.calls.some(
        (c) => c.startsWith("cosign attest --yes --type spdxjson --predicate ") && c.endsWith(ref),
      ),
    );
    assert.match(out.stdout, new RegExp(`^${name} ${ref.replaceAll(/[./]/g, "\\$&")}$`, "m"));
  }
  assert.match(
    out.calls.find((c) => c.startsWith("ko build")),
    /--platform=linux\/amd64,linux\/arm64 --image-refs /,
  );
  assert.ok(
    out.calls.some((c) =>
      /^docker buildx build --builder images --platform linux\/amd64,linux\/arm64 .* --push /.test(c),
    ),
  );
  assert.ok(out.calls.includes("docker buildx create --name images --driver docker-container"));
  assert.equal(out.calls.filter((c) => c.startsWith("cosign sign") && /:1\.2\.0/.test(c)).length, 0);
});

test("COSIGN_KEY signs with that key instead of the CI's identity", () => {
  const out = images({ VERSION: "1.2.0", PUSH: "1", IMAGE_NAMES: "broker", COSIGN_KEY: "/keys/cosign.key" });
  assert.equal(out.code, 0, out.out);
  assert.ok(
    out.calls.includes(`cosign sign --yes --key /keys/cosign.key ghcr.io/owner/repo/broker@${DIGEST}`),
  );
});

test("refused: a push of anything but a release version builds nothing", () => {
  for (const VERSION of ["dev", "0.0.0-dev", "1.2"]) {
    const out = images({ VERSION, PUSH: "1" });
    assert.equal(out.code, 1, out.out);
    assert.match(out.out, /PUSH needs a release version like 1\.2\.0/);
    assert.deepEqual(out.calls, []);
  }
});

test("refused: no version, no repository or an unknown image name", () => {
  assert.match(images({}).out, /set VERSION/);
  assert.match(images({ VERSION: "1.2.0", IMAGE_REPO: "" }).out, /set IMAGE_REPO/);
  const out = images({ VERSION: "1.2.0", IMAGE_NAMES: "broker nope" });
  assert.equal(out.code, 1);
  assert.match(out.out, /no image named nope/);
  assert.deepEqual(out.calls, []);
});

test("a signature that fails three times stops the release before its SBOM and before any later image is signed", () => {
  const out = images({ VERSION: "1.2.0", PUSH: "1" }, { cosign: 1 });
  assert.equal(out.code, 1, out.out);
  assert.equal(out.calls.filter((c) => c.startsWith("syft") || c.startsWith("cosign attest")).length, 0);
  assert.deepEqual(
    out.calls.filter((c) => c.startsWith("cosign sign")),
    Array(3).fill(`cosign sign --yes ghcr.io/owner/repo/broker@${DIGEST}`),
  );
});

test("a build that fails stops the release before anything is signed, and names the image", () => {
  const out = images({ VERSION: "1.2.0", PUSH: "1" }, { docker: 1 });
  assert.equal(out.code, 1, out.out);
  assert.match(out.out, /the build failed: web backup/);
  assert.equal(out.calls.filter((c) => c.startsWith("cosign") || c.startsWith("syft")).length, 0);
});

test("the builder two pushed Dockerfile images share is made once, before they build", () => {
  const out = images({ VERSION: "1.2.0", PUSH: "1" });
  assert.equal(out.calls.filter((c) => c.startsWith("docker buildx create")).length, 1);
  const made = out.calls.findIndex((c) => c.startsWith("docker buildx create"));
  assert.ok(made < out.calls.findIndex((c) => c.startsWith("docker buildx build")));
  const broker = images({ VERSION: "1.2.0", PUSH: "1", IMAGE_NAMES: "broker" });
  assert.equal(broker.calls.filter((c) => c.startsWith("docker buildx")).length, 0);
});
