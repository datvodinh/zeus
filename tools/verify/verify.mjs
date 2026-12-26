#!/usr/bin/env node
// Runs on this computer the tests a change needs, and remembers what passed (docs/engineering/ci.md, Before a push).
// verify.mjs [--since <ref>] [--all] [--list] [lanes] | --push (the pre-push hook, with git's list of refs on stdin)
// E2E=0 leaves the end-to-end suites out, for a change that alters no behavior.
import { spawnSync } from "node:child_process";
import {
  closeSync,
  existsSync,
  mkdirSync,
  openSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import {
  byLane,
  changed,
  cleanEnv,
  digests,
  git,
  HERE,
  ON_GITHUB,
  repoRoot,
  stateDir,
  uncommitted,
} from "./lanes.mjs";

const GO = ["shared", "project", "broker", "worker/daemon"];
const E2E = ["e2e-go", "e2e-web"];
const OPENAPI = [["both end-to-end suites, under the OpenAPI check", "mise run e2e:openapi"]];
const SANDBOX = ["the sandboxed half of the Go suite", "tools/verify/sandbox.sh"];

// The quick rules every change is held to, before anything slow: a fix they ask for would make it run again.
const RULES = [
  ["structure", "node tools/structure/check.mjs"],
  ["docs", "node tools/docs/docs.mjs"],
  ["changelog", "node tools/release/changelog.mjs check"],
  ["lint", "tools/lint/lint.sh --changed"],
];

export const STEPS = {
  proto: [
    ["buf lint and format", "mise run //proto:lint"],
    ["no breaking change", "mise run //proto:breaking"],
    ["generated code", "mise run gen:verify"],
  ],
  go: [
    ...GO.map((m) => [m, `mise run //${m}:check`]),
    ["known vulnerabilities", GO.map((m) => `(cd ${m} && govulncheck ./...)`).join(" && ")],
    ["integration", "mise run integration"],
  ],
  rust: [
    ["the core", "mise run //apps/shared:check"],
    ["licenses", "cd apps/shared && cargo deny check licenses bans"],
    ["wasm", "cd apps/shared && cargo build -p wasm --target wasm32-unknown-unknown"],
  ],
  ts: [
    ["the web app", "mise run //apps/pwa:check"],
    ["the landing page", "mise run //apps/landing:check"],
    ["the repo's tools", "mise run //tools:check"],
    ["the web build", "pnpm --dir apps/pwa --filter client build"],
  ],
  python: [["the sidecar", "mise run //worker/sandbox:check && cd worker/sandbox && uv build"]],
  desktop: [["the Linux shell", "tools/verify/desktop.sh"]],
  formal: [["the checked models", "mise run formal"]],
  "e2e-go": [["the Go suite", "mise run e2e:go"], SANDBOX],
  "e2e-web": [["the web suite", "mise run e2e:web"]],
};

export function parseArgs(argv) {
  const args = { since: "origin/main", all: false, list: false, push: false, lanes: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--since" && argv[i + 1]) args.since = argv[++i];
    else if (a === "--all" || a === "--list" || a === "--push") args[a.slice(2)] = true;
    else if (HERE.includes(a)) args.lanes.push(a);
    else throw new Error(`${a} is not a lane or an option; the lanes are ${HERE.join(", ")}`);
  }
  return args;
}

// The commits a push carries: a branch that is deleted and a tag carry none.
export function pushed(stdin) {
  return [
    ...new Set(
      stdin
        .split("\n")
        .map((line) => line.trim().split(/\s+/))
        .filter(([, sha, ref]) => ref?.startsWith("refs/heads/") && !/^0+$/.test(sha))
        .map(([, sha]) => sha),
    ),
  ];
}

const minutes = (ms) => (ms < 60_000 ? `${Math.round(ms / 1000)} s` : `${(ms / 60_000).toFixed(1)} min`);

// Both end-to-end suites with a contract change also have to drive every operation of the spec.
export function stepsOf(lanes, touched) {
  const both = touched.includes("proto") && E2E.every((l) => lanes.includes(l));
  return HERE.filter((l) => lanes.includes(l)).map((lane) => {
    if (both && lane === "e2e-go") return [lane, [...OPENAPI, SANDBOX]];
    if (both && lane === "e2e-web") return [lane, []];
    return [lane, STEPS[lane]];
  });
}

export class Passed {
  constructor(dir) {
    this.dir = dir;
    mkdirSync(join(dir, "logs"), { recursive: true });
    const month = Date.now() - 30 * 24 * 3600 * 1000;
    for (const f of [...readdirSync(dir), ...readdirSync(join(dir, "logs")).map((l) => join("logs", l))])
      if (f !== "logs" && statSync(join(dir, f)).mtimeMs < month) rmSync(join(dir, f), { force: true });
  }
  has = (lane, digest) => existsSync(join(this.dir, `${lane}-${digest}`));
  add = (lane, digest, commit) => writeFileSync(join(this.dir, `${lane}-${digest}`), `${commit}\n`);
}

function runStep(root, logs, lane, [name, command], at) {
  const log = join(logs, `${lane}-${process.pid}-${at}.log`);
  // Two end-to-end runs at once on one computer slow each other into failures, so they take turns. A process that a
  // stopped run left behind must not hold the lock: -o keeps it out of the command's hands.
  const lock = join(process.env.XDG_CACHE_HOME ?? join(homedir(), ".cache"), "app-verify-e2e.lock");
  const alone = E2E.includes(lane) && spawnSync("flock", ["--version"]).status === 0;
  if (alone && spawnSync("flock", ["-n", lock, "true"]).status !== 0)
    console.log(`verify[${lane}]: another end-to-end run is on this computer, waiting for it`);
  const words = ["mise", "exec", "--", "sh", "-c", command];
  const argv = alone ? ["flock", "-o", lock, ...words] : words;
  const out = openSync(log, "w");
  const started = Date.now();
  const r = spawnSync(argv[0], argv.slice(1), { cwd: root, env: cleanEnv, stdio: ["ignore", out, out] });
  closeSync(out);
  const took = minutes(Date.now() - started);
  if (r.status === 0) {
    console.log(`verify[${lane}]: ${name}, ok (${took})`);
    for (const line of readFileSync(log, "utf8").split("\n"))
      if (/^Passed on the second try|^\s+\d+ flaky/.test(line))
        console.log(`verify[${lane}]: ${line.trim()} (${log})`);
    return true;
  }
  const tail = readFileSync(log, "utf8").trimEnd().split("\n").slice(-60).join("\n");
  console.error(`verify[${lane}]: ${name}, FAILED (${took}): ${command}\n${tail}\nThe whole log: ${log}`);
  return false;
}

function onGitHub(lanes) {
  const there = ON_GITHUB.filter((l) => lanes.includes(l));
  if (there.length > 0)
    console.log(
      `verify: only a Mac or Windows can test ${there.join(", ")}. One run on GitHub when the work is ready: mise run verify:github`,
    );
}

function plan(root, args, commit) {
  if (args.lanes.length > 0) return args.lanes;
  if (args.all) return HERE;
  const files = changed(root, args.since, commit);
  // A branch that shares nothing with main (the pictures of pull requests) can never be merged into it.
  if (files === undefined) return [];
  if (!args.push) files.push(...uncommitted(root));
  return [...byLane(root, files).keys()];
}

function rules(root, passed) {
  let at = 0;
  let ok = true;
  for (const step of RULES) ok = runStep(root, join(passed.dir, "logs"), "rules", step, at++) && ok;
  if (!ok) console.error("verify: failed: rules. Nothing else ran");
  return ok;
}

// Whether this lane was tested on something else than the commit, also when the files changed during the run.
const moved = (root, commit, lane) =>
  git(root, "rev-parse", "HEAD") !== commit || byLane(root, uncommitted(root)).has(lane);

export function verify(root, args, commit = git(root, "rev-parse", "HEAD")) {
  const touched = plan(root, args, commit);
  const digest = digests(root, commit);
  const passed = new Passed(stateDir(root));
  const wanted = HERE.filter((l) => touched.includes(l));
  const skipped = process.env.E2E === "0" ? wanted.filter((l) => E2E.includes(l)) : [];
  const done = wanted.filter((l) => !skipped.includes(l) && passed.has(l, digest.get(l)));
  const todo = wanted.filter((l) => !skipped.includes(l) && !done.includes(l));
  if (done.length > 0) console.log(`verify: passed before for these files: ${done.join(", ")}`);
  if (skipped.length > 0) console.log(`verify: E2E=0 leaves out ${skipped.join(", ")}`);
  if (args.list) console.log(`verify: to run: ${todo.join(", ") || "nothing"}`);
  if (args.list || todo.length === 0) {
    onGitHub(touched);
    return args.list || rules(root, passed);
  }

  const loose = byLane(root, uncommitted(root));
  const mixed = todo.filter((l) => loose.has(l));
  if (args.push && (mixed.length > 0 || commit !== git(root, "rev-parse", "HEAD"))) {
    const why =
      mixed.length > 0
        ? `commit or remove what is not in the commit first: ${[...new Set(mixed.flatMap((l) => loose.get(l)))].slice(0, 10).join(", ")}`
        : `check out ${commit.slice(0, 8)} first: the tests read the working tree`;
    console.error(`verify: ${todo.join(", ")} must pass before this push. To test what is pushed, ${why}`);
    return false;
  }

  if (!rules(root, passed)) return false;
  console.log(`verify: ${todo.join(", ")}`);
  const failed = [];
  let at = 0;
  for (const [lane, steps] of stepsOf(todo, touched)) {
    // The end-to-end suites are the slow part: not worth their time while something quicker is broken.
    if (E2E.includes(lane) && failed.length > 0) {
      failed.push(lane);
      console.error(`verify[${lane}]: not run, fix ${failed[0]} first`);
      continue;
    }
    let ok = true;
    for (const step of steps) ok = runStep(root, join(passed.dir, "logs"), lane, step, at++) && ok;
    if (!ok) failed.push(lane);
    else if (moved(root, commit, lane))
      console.log(
        `verify[${lane}]: not remembered, it was tested with files that are not in ${commit.slice(0, 8)}`,
      );
    else passed.add(lane, digest.get(lane), commit);
  }
  onGitHub(touched);
  if (failed.length > 0) console.error(`verify: failed: ${failed.join(", ")}`);
  else console.log("verify: ok");
  return failed.length === 0;
}

function main(argv) {
  const args = parseArgs(argv);
  const root = repoRoot();
  if (!args.push) return verify(root, args);
  return pushed(readFileSync(0, "utf8")).every((commit) => verify(root, args, commit));
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    process.exit(main(process.argv.slice(2)) ? 0 : 1);
  } catch (error) {
    console.error(`verify: ${error.message}`);
    process.exit(1);
  }
}
