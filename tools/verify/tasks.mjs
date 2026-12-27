// Runs mise tasks with its task cache (docs/engineering/ci.md, What is remembered): a task whose sources did not
// change since it passed on this computer, in any worktree, is skipped.
import { spawnSync } from "node:child_process";
import { closeSync, existsSync, mkdtempSync, openSync, readdirSync, readFileSync, rmSync } from "node:fs";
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

const caches = () => process.env.XDG_CACHE_HOME ?? join(homedir(), ".cache");
const both = (argv, alone) => (alone ? ["flock", "-o", join(caches(), alone), ...argv] : argv);
const several = (names) => names.flatMap((n, i) => (i > 0 ? [":::", n] : [n]));

// Runs the tasks (names or patterns) and gives each one's state: passed, before (it passed for these files) or failed.
export function runTasks(root, names, { jobs, log, cache, env = {}, lock }) {
  const dir = mkdtempSync(join(tmpdir(), "verify-"));
  const report = join(dir, "report.json");
  const out = openSync(log, "a");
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
    ...several(names),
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
// A key of a dry run holds for every worktree, but not for a task with `depends`: mise knows those only in the
// folder they passed in, so in another one they may be said to run and are then skipped.
export function passedBefore(root, names, cache) {
  if (names.length === 0) return { before: [], open: [] };
  const env = taskEnv(root, cache);
  const ask = (args) => spawnSync("mise", args, { cwd: root, env, encoding: "utf8", maxBuffer: 1 << 28 });
  const dry = ask(["run", "--dry-run", "--task-cache-explain-json", ...several(names)]);
  if (dry.status !== 0) throw new Error(dry.stderr);
  const store = env.MISE_TASK_CACHE_DIR ?? join(caches(), "mise/task-artifacts");
  const versions = existsSync(store) ? readdirSync(store) : [];
  const known = (key) => versions.some((v) => existsSync(join(store, v, `${key}.json`)));
  const here = (task) => {
    const r = ask(["cache", "task", "--json", task]);
    return r.status === 0 && JSON.parse(r.stdout).some(({ entries }) => entries.some((e) => e.current));
  };
  const lines = dry.stdout.split("\n").filter((l) => l.startsWith("{"));
  const keys = new Map(lines.map((l) => JSON.parse(l)).map((d) => [d.task, d.cache_key]));
  const tasks = [...new Set([...keys.keys(), ...names.filter((n) => !n.includes("*"))])];
  const passed = new Map(tasks.map((t) => [t, known(keys.get(t)) || here(t)]));
  return { before: tasks.filter((t) => passed.get(t)), open: tasks.filter((t) => !passed.get(t)) };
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
