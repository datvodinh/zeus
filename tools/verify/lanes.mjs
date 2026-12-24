// The lanes of a change and what each one is made of (docs/engineering/ci.md, Lanes). A lane's digest is the hash of
// every committed file that feeds it, so a test that passed is known to have passed for the same files on any commit.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const AFFECTED = resolve(dirname(fileURLToPath(import.meta.url)), "../affected/affected.sh");
export const HERE = ["proto", "go", "rust", "ts", "python", "desktop", "formal", "e2e-go", "e2e-web"];
export const ON_GITHUB = ["apple", "keeper", "windows"];

// A hook exports GIT_DIR and GIT_INDEX_FILE, and a test that makes a repository of its own would write to this one.
export const cleanEnv = Object.fromEntries(
  Object.entries(process.env).filter(([k]) => !k.startsWith("GIT_")),
);

export function git(root, ...args) {
  const out = execFileSync("git", args, { cwd: root, env: cleanEnv, encoding: "utf8", maxBuffer: 1 << 28 });
  return out.trimEnd();
}

export function tryGit(root, ...args) {
  try {
    return execFileSync("git", args, {
      cwd: root,
      env: cleanEnv,
      encoding: "utf8",
      maxBuffer: 1 << 28,
      stdio: ["ignore", "pipe", "ignore"],
    }).trimEnd();
  } catch {
    return undefined;
  }
}

// Each lane with the paths of the list that feed it.
export function byLane(root, paths) {
  const out = execFileSync("bash", [AFFECTED, "--files"], {
    cwd: root,
    input: paths.map((p) => `${p}\n`).join(""),
    encoding: "utf8",
    maxBuffer: 1 << 28,
  });
  const lanes = new Map();
  for (const line of out.split("\n").filter(Boolean)) {
    const at = line.indexOf(" ");
    const lane = line.slice(0, at);
    if (!lanes.has(lane)) lanes.set(lane, []);
    lanes.get(lane).push(line.slice(at + 1));
  }
  return lanes;
}

const split = (text) => text.split("\0").filter(Boolean);

// What is in the working tree and not in the commit: a test reads it, and a push does not carry it.
export function uncommitted(root) {
  return [
    ...split(git(root, "diff", "--name-only", "-z", "HEAD")),
    ...split(git(root, "ls-files", "--others", "--exclude-standard", "-z")),
  ];
}

export function changed(root, base, commit) {
  const from = tryGit(root, "merge-base", base, commit);
  return from === undefined ? undefined : split(git(root, "diff", "--name-only", "-z", from, commit));
}

export function digests(root, commit) {
  const files = new Map();
  for (const row of split(git(root, "ls-tree", "-r", "-z", commit))) {
    const at = row.indexOf("\t");
    files.set(row.slice(at + 1), row.slice(0, at));
  }
  const out = new Map();
  for (const [lane, paths] of byLane(root, [...files.keys()])) {
    const hash = createHash("sha256");
    for (const path of paths) hash.update(`${files.get(path)}\t${path}\n`);
    out.set(lane, hash.digest("hex").slice(0, 32));
  }
  return out;
}

export function repoRoot() {
  return git(process.cwd(), "rev-parse", "--show-toplevel");
}

// The tag of the last release this commit holds.
export function lastTag(root) {
  return tryGit(root, "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*", "HEAD");
}

export function stateDir(root) {
  return join(resolve(root, git(root, "rev-parse", "--git-common-dir")), "verified");
}
