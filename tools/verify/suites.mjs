#!/usr/bin/env node
// The suites that start real programs or a database, each a list of groups that run side by side at low priority
// (docs/engineering/ci.md, The suites). suites.mjs <database|go|web>... [--openapi]
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { DATABASE, DROVE } from "./group.mjs";
import { cleanEnv, repoRoot, stateDir } from "./lanes.mjs";
import { lanes, linesOf, passedBefore, runTasks, those } from "./tasks.mjs";

export const SUITES = {
  database: ["shared", "project", "broker", "worker/daemon"].map((m) => `//${m}:integration:*`),
  go: ["//e2e/go:group:*"],
  web: ["//apps/pwa:e2e:*"],
};

// Two of these runs at once on one computer slow each other into failures, so they take turns. A run that finds all
// of its groups remembered starts none of them, and does not wait.
const LOCK = "app-verify-e2e.lock";
const FEW = 3;

const failedTests = (lines) => [...lines.matchAll(/^\s*--- FAIL: (\S+)/gm)].map((m) => m[1]);

// The reports of the whole suite, as the check of e2e/go/openapi reads them.
export function reportOf(log) {
  const ops = new Set();
  for (const line of log.split("\n")) {
    const at = line.indexOf(DROVE);
    if (at >= 0) for (const op of line.slice(at + DROVE.length).split(" ")) ops.add(op);
  }
  return [...ops].map((o) => {
    const [listener, op] = o.split(":");
    return JSON.stringify({ listener, op, status: 200 });
  });
}

function everyOperationDriven(root, log) {
  const dir = mkdtempSync(join(tmpdir(), "e2e-openapi-"));
  writeFileSync(join(dir, "report-all.jsonl"), `${reportOf(readFileSync(log, "utf8")).join("\n")}\n`);
  const args = [
    "exec",
    "--",
    "go",
    "test",
    "-count=1",
    "-run",
    "TestEverySpecOperationIsDriven",
    "./openapi",
  ];
  const r = spawnSync("mise", args, {
    cwd: join(root, "e2e/go"),
    env: { ...cleanEnv, E2E_OPENAPI_COVER: dir, E2E_OPENAPI_CHECK: "1" },
    encoding: "utf8",
  });
  rmSync(dir, { recursive: true, force: true });
  if (r.status !== 0) console.error(r.stdout + r.stderr);
  return r.status === 0;
}

// Runs the tasks and, when only a few failed, those once more by themselves: other work on the computer can stall one.
export function runSuite(root, names, { log, cache, jobs = lanes(), openapi = false }) {
  const waits = passedBefore(root, names, cache).open.length > 0;
  if (waits && spawnSync(DATABASE, ["--sweep"], { stdio: "inherit" }).status !== 0)
    return { ok: false, tasks: new Map() };
  // The name is the one e2e/go/stack sweeps by the process in it, should this one be killed.
  const programs = mkdtempSync(join(tmpdir(), `e2e-bin-${process.pid}-`));
  const options = { log, cache, lock: waits ? LOCK : undefined, env: { E2E_BIN_DIR: programs } };
  try {
    const first = runTasks(root, names, { ...options, jobs });
    const failed = those(first.tasks, "failed");
    let { ok } = first;
    if (!ok && failed.length > 0 && failed.length <= FEW) {
      const text = readFileSync(log, "utf8");
      const second = runTasks(root, failed, { ...options, jobs: 1 });
      for (const [name, state] of second.tasks) first.tasks.set(name, state);
      ({ ok } = second);
      if (ok)
        console.log(
          `Passed on the second try: ${failed.map((n) => `${n} (${failedTests(linesOf(text, n, 1e6)).join(", ")})`).join("; ")}`,
        );
    }
    if (ok && openapi) ok = everyOperationDriven(root, log);
    return { ok, tasks: first.tasks };
  } finally {
    rmSync(programs, { recursive: true, force: true });
  }
}

export function summary({ tasks }) {
  const count = (state) => those(tasks, state).length;
  return `${count("passed")} passed, ${count("before")} passed before, ${count("failed")} failed`;
}

export function printFailed(log, tasks) {
  const text = readFileSync(log, "utf8");
  const failed = those(tasks, "failed");
  for (const name of failed) console.error(`${name} FAILED\n${linesOf(text, name)}\n`);
  if (failed.length === 0) console.error(text.trimEnd().split("\n").slice(-60).join("\n"));
  console.error(`The whole log: ${log}`);
}

function main(argv) {
  const names = argv.filter((a) => a !== "--openapi");
  const wrong = names.find((n) => !SUITES[n]);
  if (wrong || names.length === 0) throw new Error(`name a suite: ${Object.keys(SUITES).join(", ")}`);
  const root = repoRoot();
  const logs = join(stateDir(root), "logs");
  mkdirSync(logs, { recursive: true });
  const log = join(logs, `${names.join("-")}-${process.pid}.log`);
  console.log(`Running ${names.join(", ")}: tail -f ${log}`);
  const r = runSuite(
    root,
    names.flatMap((n) => SUITES[n]),
    { log, openapi: argv.includes("--openapi") },
  );
  console.log(summary(r));
  if (!r.ok) printFailed(log, r.tasks);
  return r.ok ? 0 : 1;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    process.exitCode = main(process.argv.slice(2));
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
