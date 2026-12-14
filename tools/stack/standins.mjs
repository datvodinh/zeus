// The broker stack's scripts (deploy/scripts) in a throwaway checkout, with stand-ins on PATH for every outside
// program they call: each call goes to one log, so a test reads what ran and in which order. The real stack is
// started by hand (docs/product/infrastructure/run-a-broker.md); nothing here talks to Docker or a registry.
import { chmodSync, cpSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { repo, TOOLS, tempDir } from "../testkit/fixture.mjs";

const ROOT = dirname(TOOLS);

// A checkout with the stack's real scripts and settings, its origin a local repository holding `tags`.
export function stack({ env, tags = [], origin = "https://github.com/Owner/Repo.git" } = {}) {
  const r = repo({});
  for (const path of ["deploy/scripts", "deploy/backup", ".env.example", "product.json"]) {
    if (existsSync(join(ROOT, path))) cpSync(join(ROOT, path), join(r.dir, path), { recursive: true });
  }
  if (env !== undefined) r.write({ ".env": env });
  r.commit("stack");
  const remote = repo({ "README.md": "remote\n" });
  remote.commit("first");
  for (const tag of tags) remote.git("tag", tag);
  // The origin's name stays a GitHub address, as on a real server; fetching it reads the local repository.
  r.git("remote", "add", "origin", origin);
  r.git("config", `url.${remote.dir}.insteadOf`, origin);
  return r;
}

// Stand-ins: `cosign` passes the images named in `signed`; `docker` answers as a running Docker with nothing up,
// and `media probe` in the media container prints `probe` and exits with `probeCode`; host names resolve to
// `resolve` (nothing when unset).
export function standIns({ signed = [], cosign = true, resolve = "", probe = "", probeCode = 1 } = {}) {
  const bin = tempDir();
  const log = join(bin, "calls.log");
  writeFileSync(join(bin, "probe.out"), probe);
  const tool = (name, body) => {
    writeFileSync(join(bin, name), `#!/bin/sh\necho "${name} $*" >>"${log}"\n${body}\n`);
    chmodSync(join(bin, name), 0o755);
  };
  tool(
    "docker",
    `case "$1 $2" in
  "compose version") echo "Docker Compose version v2.40.0" ;;
  "compose config") echo broker ;;
  "compose exec")
    case "$*" in *"media broker media probe"*) cat "${join(bin, "probe.out")}"; exit ${probeCode} ;; esac
    exit 1 ;;
esac
exit 0`,
  );
  tool("getent", resolve ? `echo "${resolve}       STREAM $2"` : "exit 2");
  tool("dig", resolve ? `echo "${resolve}"` : "exit 0");
  tool(
    "openssl",
    `while [ $# -gt 0 ]; do
  case "$1" in -out) head -c 32 /dev/zero >"$2"; exit 0 ;; esac
  last="$1"; shift
done
printf '%0*d\\n' "$((last * 2))" 7`,
  );
  tool("nc", "exit 1");
  tool("mise", "mkdir -p volumes/broker/downloads && echo bin >volumes/broker/downloads/daemon-linux-amd64");
  tool("curl", "exit 7");
  if (cosign) {
    tool(
      "cosign",
      `for image; do :; done
case " ${signed.join(" ")} " in *" $image "*) exit 0 ;; esac
echo "Error: no matching signatures: $image" >&2
exit 1`,
    );
  }
  const calls = () => (existsSync(log) ? readFileSync(log, "utf8").trim().split("\n") : []);
  return { bin, calls };
}

export function run(r, script, args, s, env = {}) {
  return r.run("sh", [join(r.dir, script), ...args], {
    env: { PATH: `${s.bin}:${dirname(process.execPath)}:/usr/bin:/bin:/usr/sbin:/sbin`, ...env },
  });
}

export function envFile(r) {
  const text = readFileSync(join(r.dir, ".env"), "utf8");
  return Object.fromEntries(
    text
      .split("\n")
      .filter((l) => /^[A-Z_]+=/.test(l))
      .map((l) => [l.slice(0, l.indexOf("=")), l.slice(l.indexOf("=") + 1)]),
  );
}

export const RELEASED = (version, names = ["broker", "web"]) =>
  names.map((n) => `ghcr.io/owner/repo/${n}:${version}`);

export const BASE_ENV = `BROKER_HOST=localhost
COMPOSE_PROFILES=livekit,seaweedfs
COMPOSE_FILE=compose.yaml
IMAGE_REPO=ghcr.io/owner/repo
BROKER_VERSION=1.2.0
STACK_UID=501
STACK_GID=20
POSTGRES_PASSWORD=kept
S3_ACCESS_KEY=a
S3_SECRET_KEY=b
`;
