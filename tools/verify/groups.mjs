#!/usr/bin/env node
// Holds the groups to what they stand for (docs/engineering/ci.md, What is remembered): every package with tests has
// its groups, and every file that brings a lane into a push is a source of one of the lane's tasks.
import { spawnSync } from "node:child_process";
import { existsSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { parse, taggedPackages } from "./group.mjs";
import { byLane, git, HERE, repoRoot } from "./lanes.mjs";
import { taskEnv } from "./tasks.mjs";
import { CHECKS, DATABASE, PROGRAMS } from "./verify.mjs";

// The groups that are missing, or are there for nothing.
export function wrongGroups(names, packages) {
  const parts = new Map();
  for (const name of names) {
    const g = parse(name);
    parts.set(g.name, [...(parts.get(g.name) ?? []), g]);
  }
  const wrong = packages.filter((p) => !parts.has(p)).map((p) => `${p} has tests and no group`);
  for (const [name, groups] of parts) {
    const { of } = groups[0];
    const all = Array.from({ length: of }, (_, i) => groups.some((g) => g.of === of && g.part === i + 1));
    if (!packages.includes(name)) wrong.push(`${name} is a group and has no tests`);
    else if (groups.length !== of || !all.every(Boolean)) wrong.push(`${name} is not in ${of} whole parts`);
  }
  return wrong;
}

// The files of a lane that no task of it has as a source. A task's own mise.toml and the tools' versions always count.
export function unread(files, sources) {
  return files.filter((f) => !sources.has(f) && !/(^|\/)mise\.toml$/.test(f));
}

function explained(root, names) {
  const words = names.flatMap((n, i) => (i > 0 ? [":::", n] : [n]));
  const args = ["run", "--dry-run", "--force", "--task-cache-explain-json", ...words];
  const r = spawnSync("mise", args, { cwd: root, env: taskEnv(root), encoding: "utf8", maxBuffer: 1 << 28 });
  if (r.status !== 0) throw new Error(r.stderr);
  const rows = r.stdout.split("\n").filter((l) => l.startsWith("{"));
  return rows.map((l) => {
    const { task, source_paths } = JSON.parse(l);
    const folder = task.slice(2, task.indexOf(":", 2));
    return { task, sources: source_paths.map((p) => join(folder, p)) };
  });
}

const withTests = (dir) =>
  readdirSync(dir, { withFileTypes: true })
    .filter((d) => d.isDirectory() && readdirSync(join(dir, d.name)).some((f) => f.endsWith("_test.go")))
    .map((d) => d.name);

export function check(root) {
  const lanes = HERE.map((lane) => ({
    lane,
    names: [CHECKS, DATABASE, PROGRAMS].flatMap((t) => t[lane] ?? []),
  }));
  const tasks = explained(root, [...new Set(lanes.flatMap((l) => l.names))]);
  const named = (names) =>
    tasks.filter(({ task }) =>
      names.some((n) => (n.endsWith("*") ? task.startsWith(n.slice(0, -1)) : task === n)),
    );
  const wrong = [];
  const groups = (pattern, packages) => {
    const names = named([pattern]).map((t) => t.task);
    for (const w of wrongGroups(names, packages)) wrong.push(`${pattern}: ${w}`);
  };
  groups("//e2e/go:group:*", withTests(join(root, "e2e/go")));
  groups("//project:integration:*", taggedPackages(join(root, "project"), "integration"));
  groups("//apps/pwa:e2e:*", ["web"]);

  const files = git(root, "ls-files", "-z")
    .split("\0")
    .filter((f) => f && existsSync(join(root, f)));
  const touching = byLane(root, files);
  for (const { lane, names } of lanes) {
    const sources = new Set(named(names).flatMap((t) => t.sources));
    const missed = unread(touching.get(lane) ?? [], sources);
    if (missed.length > 0)
      wrong.push(
        `${lane}: no task has as a source ${missed.length} files: ${missed.slice(0, 12).join(", ")}`,
      );
  }

  const known = new Set([...files, ...git(root, "ls-files", "-oz", "--exclude-standard").split("\0")]);
  for (const { task, sources } of tasks) {
    const ignored = sources.filter((s) => !known.has(s));
    if (ignored.length > 0) wrong.push(`${task}: git ignores its sources ${ignored.slice(0, 5).join(", ")}`);
  }
  return wrong;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const wrong = check(repoRoot());
  for (const w of wrong) console.error(w);
  process.exitCode = wrong.length > 0 ? 1 : 0;
}
