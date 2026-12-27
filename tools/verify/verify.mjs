#!/usr/bin/env node
// Runs on this computer the tests a change needs that did not pass before (docs/engineering/ci.md, Before a push).
// verify.mjs [--since <ref>] [--all] [--e2e] [--list] [lanes] | --push (the pre-push hook, git's list of refs on stdin)
// The end-to-end suites run once a day (tools/daily), and here only with --e2e or by the name of their lane.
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
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import {
  byLane,
  changed,
  cleanEnv,
  git,
  HERE,
  ON_GITHUB,
  repoRoot,
  stateDir,
  uncommitted,
} from "./lanes.mjs";
import { printFailed, runSuite, SUITES, summary } from "./suites.mjs";
import { passedBefore, runTasks, lanes as sideBySide } from "./tasks.mjs";

const GO = ["shared", "project", "broker", "worker/daemon"];
const MAIN = "origin/main";
const E2E = ["e2e-go", "e2e-web"];

// The quick rules every change is held to, before anything slow: a fix they ask for would make it run again.
const RULES = [
  ["structure", "node tools/structure/check.mjs"],
  ["groups", "node tools/verify/groups.mjs"],
  ["docs", "node tools/docs/docs.mjs"],
  ["changelog", "node tools/release/changelog.mjs check"],
  ["lint", "tools/lint/lint.sh --changed"],
];

// The mise tasks of each lane. All but proto:breaking, which compares with main, are remembered when they pass.
export const CHECKS = {
  proto: ["//proto:lint", "//proto:breaking", "//:gen:verify"],
  go: [
    ...GO.flatMap((m) => ["lint", "compile", "test", "vulnerabilities"].map((t) => `//${m}:${t}`)),
    "//worker/daemon:release:check",
  ],
  rust: ["//apps/shared:check", "//apps/shared:licenses", "//apps/pwa:wasm"],
  ts: ["//apps/pwa:check", "//apps/landing:check", "//tools:check", "//apps/pwa:build"],
  python: ["//worker/sandbox:check"],
  desktop: ["//apps/pwa/desktop:check"],
  formal: ["//:formal"],
};
export const DATABASE = { go: SUITES.database };
export const PROGRAMS = { "e2e-go": [...SUITES.go, "//e2e/go:sandbox"], "e2e-web": SUITES.web };

export function parseArgs(argv) {
  const args = { since: MAIN, e2e: false, all: false, list: false, push: false, lanes: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--since" && argv[i + 1]) args.since = argv[++i];
    else if (["--all", "--e2e", "--list", "--push"].includes(a)) args[a.slice(2)] = true;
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

// A folder of the state, without what is older than a month.
function kept(root, name) {
  const dir = join(stateDir(root), name);
  mkdirSync(dir, { recursive: true });
  const month = Date.now() - 30 * 24 * 3600 * 1000;
  for (const f of readdirSync(dir)) if (statSync(join(dir, f)).mtimeMs < month) rmSync(join(dir, f));
  return dir;
}

function rules(root, logs) {
  let ok = true;
  for (const [name, command] of RULES) {
    const log = join(logs, `rules-${name}-${process.pid}.log`);
    const out = openSync(log, "w");
    const started = Date.now();
    const words = ["exec", "--", "sh", "-c", command];
    const r = spawnSync("mise", words, { cwd: root, env: cleanEnv, stdio: ["ignore", out, out] });
    closeSync(out);
    const took = minutes(Date.now() - started);
    if (r.status === 0) {
      console.log(`verify[rules]: ${name}, ok (${took})`);
      continue;
    }
    ok = false;
    const tail = readFileSync(log, "utf8").trimEnd().split("\n").slice(-60).join("\n");
    console.error(`verify[rules]: ${name}, FAILED (${took}): ${command}\n${tail}\nThe whole log: ${log}`);
  }
  if (!ok) console.error("verify: failed: rules. Nothing else ran");
  return ok;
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

// A commit that passed whole may be pushed while the next work is already in the folder. It counts only when the folder
// held that very commit at the start and at the end.
const holds = (root, commit, lanes) => {
  const loose = byLane(root, uncommitted(root));
  return git(root, "rev-parse", "HEAD") === commit && !lanes.some((l) => loose.has(l));
};

const of = (table, lanes) => HERE.filter((l) => lanes.includes(l)).flatMap((l) => table[l] ?? []);

function phase(logs, name, tasks, run) {
  if (tasks.length === 0) return true;
  const log = join(logs, `${name}-${process.pid}.log`);
  const started = Date.now();
  const r = run(tasks, log);
  console.log(`verify[${name}]: ${summary(r)} (${minutes(Date.now() - started)})`);
  if (!r.ok) printFailed(log, r.tasks);
  return r.ok;
}

// Runs what the change needs and did not pass for its files yet. `cache` is another place to remember it in.
export function verify(root, args, commit = git(root, "rev-parse", "HEAD"), cache) {
  if (args.push && existsSync(join(kept(root, "commits"), commit))) {
    console.log(`verify: ${commit.slice(0, 8)} passed before`);
    return true;
  }
  const touched = plan(root, args, commit);
  const wanted = HERE.filter((l) => touched.includes(l));
  const daily = args.e2e || args.lanes.length > 0 ? [] : wanted.filter((l) => E2E.includes(l));
  const todo = wanted.filter((l) => !daily.includes(l));
  if (daily.length > 0) console.log(`verify: left to the daily run: ${daily.join(", ")}`);
  if (args.list) {
    const tasks = [CHECKS, DATABASE, PROGRAMS].flatMap((t) => of(t, todo));
    const { before, open } = passedBefore(root, tasks);
    console.log(`verify: ${todo.join(", ") || "no lane"}: ${before.length} passed before`);
    console.log(`verify: to run: ${open.join(", ") || "nothing"}`);
    onGitHub(touched);
    return true;
  }

  const loose = byLane(root, uncommitted(root));
  const mixed = todo.filter((l) => loose.has(l));
  if (args.push && todo.length > 0 && (mixed.length > 0 || commit !== git(root, "rev-parse", "HEAD"))) {
    const why =
      mixed.length > 0
        ? `commit or remove what is not in the commit first: ${[...new Set(mixed.flatMap((l) => loose.get(l)))].slice(0, 10).join(", ")}`
        : `check out ${commit.slice(0, 8)} first: the tests read the working tree`;
    console.error(`verify: ${todo.join(", ")} must pass before this push. To test what is pushed, ${why}`);
    return false;
  }

  const held = args.lanes.length === 0 && args.since === MAIN && holds(root, commit, todo);
  const logs = kept(root, "logs");
  if (!rules(root, logs)) return false;
  if (todo.length > 0) console.log(`verify: ${todo.join(", ")}`);
  const jobs = sideBySide();
  const suite = (openapi) => (tasks, log) => runSuite(root, tasks, { log, cache, jobs, openapi });
  // Each check uses every processor by itself, so few of them run at once.
  const checked = phase(logs, "checks", of(CHECKS, todo), (tasks, log) =>
    runTasks(root, tasks, { log, cache, jobs: 2 }),
  );
  const stored = phase(logs, "database", of(DATABASE, todo), suite(false));
  let ok = checked && stored;
  const programs = of(PROGRAMS, todo);
  // The end-to-end suites are the slow part: not worth their time while something quicker is broken.
  if (!ok && programs.length > 0) console.error("verify[end-to-end]: not run, fix the rest first");
  // Both suites with a contract change also have to drive every operation of the spec.
  const both = touched.includes("proto") && E2E.every((l) => todo.includes(l));
  if (ok) ok = phase(logs, "end-to-end", programs, suite(both));
  if (ok && held && holds(root, commit, todo)) writeFileSync(join(kept(root, "commits"), commit), "");
  onGitHub(touched);
  if (ok) console.log("verify: ok");
  else console.error("verify: failed");
  return ok;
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
