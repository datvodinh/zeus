// Runs mise tasks with its task cache (docs/engineering/ci.md, What is remembered): a task whose sources did not
// change since it passed on this computer, in any worktree, is skipped.
import { spawnSync } from "node:child_process";
import { closeSync, mkdtempSync, openSync, readFileSync, rmSync } from "node:fs";
import { availableParallelism, homedir, loadavg, tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { cleanEnv } from "./lanes.mjs";

const MOST_LANES = 6;

// A test here mostly waits, for about two processors a lane. Fewer lanes run while other work has the computer.
export function lanes(cpus = availableParallelism(), load = loadavg()[0]) {
  return Math.max(2, Math.min(MOST_LANES, Math.floor((cpus - load) / 2)));
}

// A worktree inside the repository would also load the main checkout's mise.toml, and share no result.
export function taskEnv(root, cache) {
  const env = { ...cleanEnv, MISE_CEILING_PATHS: dirname(root), MISE_TASK_CACHE_MAX_AGE: "30d" };
  return cache ? { ...env, MISE_TASK_CACHE_DIR: cache } : env;
}

const both = (argv, alone) =>
  alone
    ? ["flock", "-o", join(process.env.XDG_CACHE_HOME ?? join(homedir(), ".cache"), alone), ...argv]
    : argv;

// Runs the tasks (names or patterns) and gives each one's state: passed, before (it passed for these files) or failed.
export function runTasks(root, names, { jobs, log, cache, env = {}, lock }) {
  const dir = mkdtempSync(join(tmpdir(), "verify-"));
  const report = join(dir, "report.json");
  const out = openSync(log, "a");
  const words = names.flatMap((n, i) => (i > 0 ? [":::", n] : [n]));
  const argv = [
    "mise",
    "run",
    "-c",
    "-j",
    String(jobs),
    "--output",
    "prefix",
    "--report-file",
    report,
    ...words,
  ];
  const [program, ...args] = both(["nice", "-n", "10", ...argv], lock);
  const r = spawnSync(program, args, {
    cwd: root,
    env: { ...taskEnv(root, cache), ...env },
    stdio: ["ignore", out, out],
  });
  closeSync(out);
  try {
    return { ok: r.status === 0, tasks: states(JSON.parse(readFileSync(report, "utf8"))) };
  } catch {
    return { ok: false, tasks: new Map() };
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

// Which of the tasks passed for the files as they are, and which would run. A task that is never remembered would.
export function passedBefore(root, names) {
  const before = [];
  const open = [];
  for (const name of names) {
    const args = ["cache", "task", "--json", name];
    const r = spawnSync("mise", args, {
      cwd: root,
      env: taskEnv(root),
      encoding: "utf8",
      maxBuffer: 1 << 26,
    });
    const found = r.status === 0 ? JSON.parse(r.stdout) : [];
    if (found.length === 0) open.push(name);
    for (const { task, entries } of found) (entries.some((e) => e.current) ? before : open).push(task);
  }
  return { before, open };
}

export function states(report) {
  const as = { passed: "passed", skipped: "before", cached: "before" };
  return new Map(report.tasks.map((t) => [t.name, as[t.status] ?? "failed"]));
}

export const those = (tasks, state) => [...tasks].filter(([, s]) => s === state).map(([name]) => name);

// The last lines one task wrote. A run of a single task has no names before its lines.
export function linesOf(log, name, most = 60) {
  const all = log.trimEnd().split("\n");
  const own = all.filter((l) => l.startsWith(`[${name}] `)).map((l) => l.slice(name.length + 3));
  return (own.length > 0 ? own : all).slice(-most).join("\n");
}
