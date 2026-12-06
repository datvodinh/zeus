#!/usr/bin/env node
// Frozen docs check (docs/README.md, "What each folder is for"). Part of the pre-commit hook.
//
//   node tools/docs/frozen.mjs    refuses a staged change to an existing audit or to a finished project
//
// An audit (docs/audits/) and a finished project (docs/projects/finished/<name>/) are point in time: once
// committed they are never edited, renamed or removed. What stays allowed: a new audit, a project folder moving
// into finished/ (its last edit), a finished project moving back out to be reopened, and the two README indexes.
import { execFileSync } from "node:child_process";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8" });

const FROZEN = /^docs\/(audits\/(?!README\.md$)|projects\/finished\/(?!README\.md$))/;
const FINISHED = /^docs\/projects\/finished\/([^/]+)\//;
// An active or a stale project folder: where a reopened project goes back to.
const OPEN_PROJECT = /^docs\/projects\/(?!finished\/)(stale\/)?[^/]+\//;

const inHead = (path) => {
  try {
    return git("ls-tree", "HEAD", "--", path).trim() !== "";
  } catch {
    return false; // no commit yet
  }
};

const problems = [];
const staged = git("diff", "--cached", "--name-status", "-M", "-z").split("\0").filter(Boolean);
for (let i = 0; i < staged.length; ) {
  const kind = staged[i++][0];
  const from = staged[i++];
  const to = kind === "R" || kind === "C" ? staged[i++] : from;

  if (kind === "M" || kind === "D" || kind === "T") {
    if (FROZEN.test(from)) problems.push(from);
  } else if (kind === "R") {
    // Out of a frozen folder: only a finished project going back to an open project folder.
    if (FROZEN.test(from) && !(FINISHED.test(from) && OPEN_PROJECT.test(to))) problems.push(from);
  } else if (kind === "A" || kind === "C") {
    // A new file inside a project that was already finished.
    const project = FINISHED.exec(to);
    if (project && inHead(`docs/projects/finished/${project[1]}`)) problems.push(to);
  }
}

for (const p of problems)
  console.error(`${p}: an audit or a finished project is never changed after it lands`);
if (problems.length) {
  console.error(
    "\nfrozen: write a new dated audit that names the one it corrects, or move the project back out of finished/.",
  );
  process.exit(1);
}
