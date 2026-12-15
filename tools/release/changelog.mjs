#!/usr/bin/env node
// The changelog and the version (docs/engineering/development.md, Releases): CHANGELOG.md's newest numbered heading
// is the version every part is released at. Commands: check, version, notes [version], pending, and
// cut patch|minor|major, which release.yml runs.
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

export const SECTIONS = [
  "Everywhere",
  "iPhone, iPad and Mac",
  "Web and desktop",
  "Broker",
  "Daemon",
  "Upgrading",
];
export const BUMPS = ["patch", "minor", "major"];
const UNRELEASED = "Unreleased";
const RELEASED = /^(\d+)\.(\d+)\.(\d+) \((\d{4}-\d{2}-\d{2})\)$/;
const APPLE = "apps/apple/Project.swift";
const MARKETING = /("MARKETING_VERSION": ")[^"]*(")/g;
// A commit that only touches these changes nothing a user or an operator would notice.
const QUIET =
  /^(docs\/|\.github\/|e2e\/|tools\/|apps\/pwa\/e2e\/|\.githooks\/)|\.md$|_test\.go$|\.test\.[a-z]+$/;

const numbers = (version) => version.split(".").map(Number);

export function newer(a, b) {
  const [x, y] = [numbers(a), numbers(b)];
  for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] > y[i];
  return false;
}

export function bump(version, kind) {
  const [major, minor, patch] = numbers(version);
  if (kind === "major") return `${major + 1}.0.0`;
  if (kind === "minor") return `${major}.${minor + 1}.0`;
  if (kind === "patch") return `${major}.${minor}.${patch + 1}`;
  throw new Error(`the bump is one of ${BUMPS.join(", ")}, not ${kind}`);
}

function validDate(date) {
  const at = new Date(`${date}T00:00:00Z`);
  return !Number.isNaN(at.getTime()) && at.toISOString().slice(0, 10) === date;
}

// Splits the file at its `## ` headings. Lines are 1-based, as an editor shows them.
export function parse(text) {
  const lines = text.split("\n");
  const entries = [];
  let intro = lines.length;
  for (let i = 0; i < lines.length; i++) {
    if (!lines[i].startsWith("## ")) continue;
    if (entries.length === 0) intro = i;
    else entries.at(-1).end = i;
    const title = lines[i].slice(3).trim();
    const released = RELEASED.exec(title);
    entries.push({
      title,
      line: i + 1,
      start: i + 1,
      end: lines.length,
      version: released ? `${Number(released[1])}.${Number(released[2])}.${Number(released[3])}` : "",
      date: released ? released[4] : "",
    });
  }
  for (const entry of entries) entry.body = lines.slice(entry.start, entry.end).join("\n").trim();
  return { lines, intro, entries };
}

function checkBody(entry, lines, problems) {
  let last = -1;
  let section = "";
  let bullets = 0;
  const closeSection = (line) => {
    if (section && bullets === 0)
      problems.push(`line ${line}: "${section}" has no line under it; remove the heading`);
  };
  for (let i = entry.start; i < entry.end; i++) {
    const text = lines[i];
    if (text.startsWith("### ")) {
      closeSection(i);
      section = text.slice(4).trim();
      bullets = 0;
      const at = SECTIONS.indexOf(section);
      if (at < 0)
        problems.push(`line ${i + 1}: "${section}" is not a section; use one of: ${SECTIONS.join(", ")}`);
      else if (at <= last)
        problems.push(`line ${i + 1}: "${section}" is out of order or twice; keep ${SECTIONS.join(", ")}`);
      else last = at;
    } else if (/^#{1,2} |^#{4,} /.test(text)) {
      problems.push(`line ${i + 1}: only "### <section>" headings go under a version`);
    } else if (text.startsWith("- ")) {
      if (!section)
        problems.push(`line ${i + 1}: a line goes under a section heading (### ${SECTIONS[0]}, ...)`);
      bullets++;
    } else if (section && text.trim() !== "" && !text.startsWith("  ")) {
      problems.push(
        `line ${i + 1}: under a section every line starts with "- " (indent what continues it by two spaces)`,
      );
    }
  }
  closeSection(entry.end);
  return last >= 0;
}

export function check(text) {
  const problems = [];
  const { lines, entries } = parse(text);
  if (lines[0] !== "# Changelog") problems.push('line 1: the file starts with "# Changelog"');
  if (entries[0]?.title !== UNRELEASED) problems.push(`the first "## " heading is "## ${UNRELEASED}"`);
  let previous;
  for (const [index, entry] of entries.entries()) {
    const hasLines = checkBody(entry, lines, problems);
    if (entry.title === UNRELEASED) {
      if (index > 0) problems.push(`line ${entry.line}: "## ${UNRELEASED}" comes once, first`);
      continue;
    }
    if (!entry.version) {
      problems.push(
        `line ${entry.line}: a version heading reads "## 1.2.3 (2026-01-31)", not "## ${entry.title}"`,
      );
      continue;
    }
    if (!validDate(entry.date)) problems.push(`line ${entry.line}: ${entry.date} is not a date`);
    if (!hasLines)
      problems.push(`line ${entry.line}: ${entry.version} says nothing; a version has at least one section`);
    if (previous) {
      if (!newer(previous.version, entry.version))
        problems.push(`line ${entry.line}: ${entry.version} is not older than ${previous.version} above it`);
      if (entry.date > previous.date)
        problems.push(`line ${entry.line}: ${entry.version} is dated after ${previous.version}`);
    }
    previous = entry;
  }
  if (!previous) problems.push("no released version: the file needs one numbered heading to count from");
  return problems;
}

export function current(text) {
  const entry = parse(text).entries.find((e) => e.version);
  if (!entry) throw new Error("CHANGELOG.md names no released version");
  return entry.version;
}

export function notes(text, name = UNRELEASED) {
  const entry = parse(text).entries.find((e) => e.title === name || e.version === name);
  if (!entry) throw new Error(`CHANGELOG.md has no "${name}"`);
  return entry.body;
}

export function cut(text, kind, date) {
  const problems = check(text);
  if (problems.length > 0) throw new Error(`CHANGELOG.md is not in shape:\n${problems.join("\n")}`);
  if (!validDate(date)) throw new Error(`${date} is not a date`);
  const { lines, entries } = parse(text);
  const open = entries[0];
  if (!/^- /m.test(open.body)) throw new Error(`nothing to release: "## ${UNRELEASED}" has no line`);
  const version = bump(current(text), kind);
  const head = [...lines.slice(0, open.start), "", `## ${version} (${date})`, "", open.body, ""];
  const next = [...head, ...lines.slice(open.end)].join("\n");
  const after = check(next);
  if (after.length > 0)
    throw new Error(`${version} would leave CHANGELOG.md not in shape:\n${after.join("\n")}`);
  return { version, text: next };
}

export function setAppleVersion(source, version) {
  const found = source.match(MARKETING) ?? [];
  if (found.length !== 1)
    throw new Error(`${APPLE} has ${found.length} "MARKETING_VERSION" literals, not one`);
  return source.replaceAll(MARKETING, `$1${version}$2`);
}

function git(root, ...args) {
  return execFileSync("git", args, { cwd: root, encoding: "utf8", maxBuffer: 1 << 26 }).trim();
}

// The last release: its tag, or before the first tag the commit that wrote the version into this file.
function lastRelease(root, version) {
  try {
    return git(root, "rev-parse", "--verify", "--quiet", `refs/tags/v${version}^{commit}`);
  } catch {
    return git(root, "log", "--format=%H", `-S## ${version} (`, "--", "CHANGELOG.md").split("\n").at(-1);
  }
}

export function pending(root, version) {
  const base = lastRelease(root, version);
  if (!base) return [];
  const range = `${base}..HEAD`;
  const log = (...args) => git(root, "log", "--first-parent", "--diff-merges=first-parent", ...args, range);
  const noted = new Set(log("--format=%H", "--", "CHANGELOG.md").split("\n"));
  const out = [];
  for (const block of log("--format=%x01%H%x09%h%x09%s", "--name-only").split("\x01").slice(1)) {
    const [head, ...files] = block.split("\n").filter(Boolean);
    const [hash, short, subject] = head.split("\t");
    if (!noted.has(hash) && files.some((f) => !QUIET.test(f))) out.push(`${short} ${subject}`);
  }
  return out;
}

function main(argv) {
  const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
  const file = join(root, "CHANGELOG.md");
  const text = readFileSync(file, "utf8");
  const [command, arg] = argv;
  if (command === "check") {
    const problems = check(text).map((p) => `CHANGELOG.md: ${p}`);
    try {
      setAppleVersion(readFileSync(join(root, APPLE), "utf8"), "0.0.0");
    } catch (error) {
      problems.push(error.message);
    }
    if (problems.length > 0) throw new Error(problems.join("\n"));
  } else if (command === "version") {
    console.log(current(text));
  } else if (command === "notes") {
    console.log(notes(text, arg));
  } else if (command === "pending") {
    const commits = pending(root, current(text));
    if (commits.length > 0) console.log(commits.join("\n"));
  } else if (command === "cut") {
    const today = process.env.RELEASE_DATE || new Date().toISOString().slice(0, 10);
    const next = cut(text, arg, today);
    const apple = setAppleVersion(readFileSync(join(root, APPLE), "utf8"), next.version);
    writeFileSync(file, next.text);
    writeFileSync(join(root, APPLE), apple);
    console.log(next.version);
  } else {
    throw new Error(
      "usage: changelog.mjs check | version | notes [version] | pending | cut patch|minor|major",
    );
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    main(process.argv.slice(2));
  } catch (error) {
    console.error(error.message);
    process.exit(1);
  }
}
