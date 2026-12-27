// Runs mise tasks with its task cache (docs/engineering/ci.md, What is remembered): a task whose sources did not
// change since it passed on this computer, in any worktree, is skipped.
import { spawnSync } from "node:child_process";
import {
  closeSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  openSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { availableParallelism, homedir, loadavg, tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { cleanEnv } from "./lanes.mjs";

const MOST_LANES = 6;
const MONTH = 30 * 24 * 3600 * 1000;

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
  const before = keysOf(root, names, cache);
  const [program, ...args] = both(["nice", "-n", "10", ...argv], lock);
  const r = spawnSync(program, args, {
    cwd: root,
    env: { ...taskEnv(root, cache), ...env },
    stdio: ["ignore", out, out],
  });
  closeSync(out);
  let tasks;
  try {
    tasks = states(JSON.parse(readFileSync(report, "utf8")));
  } catch {
    return { ok: false, tasks: new Map() };
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
  note(root, names, cache, before, tasks);
  return { ok: r.status === 0, tasks };
}

// The key of each task for the files as they are, from a dry run. It names the task's own files and is the same in
// every folder. For a task with `depends` mise remembers under another one, which it knows only once those ran.
function keysOf(root, names, cache) {
  const args = ["run", "--dry-run", "--task-cache-explain-json", ...several(names)];
  const dry = spawnSync("mise", args, {
    cwd: root,
    env: taskEnv(root, cache),
    encoding: "utf8",
    maxBuffer: 1 << 28,
  });
  if (dry.status !== 0) throw new Error(dry.stderr);
  const lines = dry.stdout.split("\n").filter((l) => l.startsWith("{"));
  return new Map(lines.map((l) => JSON.parse(l)).map((d) => [d.task, d.cache_key]));
}

// So a run writes down the key of each task that passed, beside mise's own store, while its files stayed the same.
const notes = (cache) => join(cache ?? caches(), "app-verify-passed");
function note(root, names, cache, before, tasks) {
  const dir = notes(cache);
  mkdirSync(dir, { recursive: true });
  for (const f of readdirSync(dir))
    if (statSync(join(dir, f), { throwIfNoEntry: false })?.mtimeMs < Date.now() - MONTH)
      rmSync(join(dir, f), { force: true });
  const after = keysOf(root, names, cache);
  for (const [task, key] of before)
    if (after.get(task) === key && ["passed", "before"].includes(tasks.get(task)))
      writeFileSync(join(dir, key), "");
}

// Which of the tasks passed for the files as they are, and which would run. A task that is never remembered would.
export function passedBefore(root, names, cache) {
  if (names.length === 0) return { before: [], open: [] };
  const store = cache ?? process.env.MISE_TASK_CACHE_DIR ?? join(caches(), "mise/task-artifacts");
  const versions = existsSync(store) ? readdirSync(store) : [];
  const known = (key) =>
    existsSync(join(notes(cache), key)) || versions.some((v) => existsSync(join(store, v, `${key}.json`)));
  const keys = keysOf(root, names, cache);
  const tasks = [...new Set([...keys.keys(), ...names.filter((n) => !n.includes("*"))])];
  const passed = (t) => keys.has(t) && known(keys.get(t));
  return { before: tasks.filter(passed), open: tasks.filter((t) => !passed(t)) };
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
