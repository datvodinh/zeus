#!/usr/bin/env node
// The changelog and the version (docs/engineering/development.md, Releases): CHANGELOG.md's newest heading is the
// version every part is released at, and changes/ holds what the next one says. Commands: check, version,
// notes [version], next, and cut, which release.yml runs on every push to main.
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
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
export const OTHER = "Other changes";
// The first number stays: a breaking change goes up the middle number, as a feature does, and its Upgrading lines
// say what to do by hand (docs/engineering/development.md, Releases).
export const KINDS = { breaking: "minor", feature: "minor", fix: "patch" };
const RANK = Object.keys(KINDS);
const CHANGE = /^[a-z0-9]+(?:-[a-z0-9]+)*\.(fix|feature|breaking)\.md$/;
const RELEASED = /^(\d+)\.(\d+)\.(\d+) \((\d{4}-\d{2}-\d{2})\)$/;
const APPLE = "apps/apple/Project.swift";
const MARKETING = /("MARKETING_VERSION": ")[^"]*(")/g;
// What a release ships. A commit that touches none of it, or only its tests, pages and task files, is no version.
const SHIPS = /^(apps|broker|project|shared|worker|proto|design|deploy)\/|^compose\.yaml$/;
const QUIET =
  /^apps\/(landing|pwa\/e2e)\/|(^|\/)[Tt]ests?\/|(^|\/)mise\.toml$|\.md$|_test\.(go|rs)$|\.test\.[a-z]+$/;
const MERGE = /^Merge pull request #(\d+) from /;

const numbers = (version) => version.split(".").map(Number);

export function newer(a, b) {
  const [x, y] = [numbers(a), numbers(b)];
  for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] > y[i];
  return false;
}

export function bump(version, level) {
  const [major, minor, patch] = numbers(version);
  if (level === "minor") return `${major}.${minor + 1}.0`;
  return `${major}.${minor}.${patch + 1}`;
}

function validDate(date) {
  const at = new Date(`${date}T00:00:00Z`);
  return !Number.isNaN(at.getTime()) && at.toISOString().slice(0, 10) === date;
}

// Reads the `### <section>` blocks of lines[start, end): each section's lines, a line with what continues it.
// `lead` lets plain text come before the first section, as a version's opening words do.
function sections(lines, start, end, allowed, lead, problems) {
  const found = new Map();
  let last = -1;
  let name = "";
  const close = (line) => {
    if (name && found.get(name)?.length === 0) problems.push(`line ${line}: "${name}" has no line under it`);
  };
  for (let i = start; i < end; i++) {
    const text = lines[i];
    if (text.startsWith("### ")) {
      close(i);
      name = text.slice(4).trim();
      const at = allowed.indexOf(name);
      if (at < 0)
        problems.push(`line ${i + 1}: "${name}" is not a section; use one of: ${allowed.join(", ")}`);
      else if (at <= last) problems.push(`line ${i + 1}: "${name}" is out of order or twice`);
      else last = at;
      found.set(name, []);
    } else if (/^#{1,2} |^#{4,} /.test(text)) {
      problems.push(`line ${i + 1}: only "### <section>" headings go here`);
    } else if (text.startsWith("- ")) {
      if (name) found.get(name).push(text);
      else problems.push(`line ${i + 1}: a line goes under a section heading (### ${allowed[0]}, ...)`);
    } else if (name && text.startsWith("  ") && found.get(name).length > 0) {
      found.get(name).push(`${found.get(name).pop()}\n${text}`);
    } else if (text.trim() !== "" && (name || !lead)) {
      problems.push(`line ${i + 1}: every line starts with "- " (indent what continues it by two spaces)`);
    }
  }
  close(end);
  return found;
}

// Splits the file at its `## ` headings. Lines are 1-based, as an editor shows them.
export function parse(text) {
  const lines = text.split("\n");
  const entries = [];
  for (let i = 0; i < lines.length; i++) {
    if (!lines[i].startsWith("## ")) continue;
    if (entries.length > 0) entries.at(-1).end = i;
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
  return { lines, entries };
}

export function check(text) {
  const problems = [];
  const { lines, entries } = parse(text);
  if (lines[0] !== "# Changelog") problems.push('line 1: the file starts with "# Changelog"');
  let previous;
  for (const entry of entries) {
    const found = sections(lines, entry.start, entry.end, [...SECTIONS, OTHER], true, problems);
    if (!entry.version) {
      problems.push(
        `line ${entry.line}: a version heading reads "## 1.2.3 (2026-01-31)", not "## ${entry.title}"`,
      );
      continue;
    }
    if (!validDate(entry.date)) problems.push(`line ${entry.line}: ${entry.date} is not a date`);
    if (found.size === 0)
      problems.push(`line ${entry.line}: ${entry.version} says nothing; a version has a section`);
    if (previous) {
      if (!newer(previous.version, entry.version))
        problems.push(`line ${entry.line}: ${entry.version} is not older than ${previous.version} above it`);
      if (entry.date > previous.date)
        problems.push(`line ${entry.line}: ${entry.version} is dated after ${previous.version}`);
    }
    previous = entry;
  }
  if (!previous) problems.push("no version: the file needs one numbered heading to count from");
  return problems;
}

// One file of changes/: `<name>.<fix|feature|breaking>.md`, its lines under the sections they belong to.
export function readChange(name, text) {
  const problems = [];
  if (!CHANGE.test(name))
    return { name, problems: [`is not named <words-with-dashes>.<${RANK.toReversed().join("|")}>.md`] };
  const kind = name.split(".").at(-2);
  const lines = text.split("\n");
  const found = sections(lines, 0, lines.length, SECTIONS, false, problems);
  if (found.size === 0) problems.push("says nothing: it needs a section heading and a line under it");
  if (kind === "breaking" && !found.has("Upgrading"))
    problems.push('is breaking and has no "### Upgrading" that says what to do by hand');
  return { name, kind, found, problems };
}

export function current(text) {
  const entry = parse(text).entries.find((e) => e.version);
  if (!entry) throw new Error("CHANGELOG.md names no version");
  return entry.version;
}

export function notes(text, version) {
  const entry = parse(text).entries.find((e) => e.version === (version ?? current(text)));
  if (!entry) throw new Error(`CHANGELOG.md has no ${version}`);
  return entry.body;
}

// The next version from the change files and the commits that had none, or nothing when there is neither.
export function next(text, changes, others, date) {
  if (changes.length === 0 && others.length === 0) return undefined;
  const ordered = changes.toSorted(
    (a, b) => RANK.indexOf(a.kind) - RANK.indexOf(b.kind) || (a.name < b.name ? -1 : 1),
  );
  const version = bump(current(text), KINDS[ordered[0]?.kind]);
  const blocks = SECTIONS.map((name) => [name, ordered.flatMap((c) => c.found.get(name) ?? [])]);
  blocks.push([OTHER, others.map((title) => `- ${title}`)]);
  const body = blocks
    .filter(([, lines]) => lines.length > 0)
    .map(([name, lines]) => `### ${name}\n\n${lines.join("\n")}`)
    .join("\n\n");
  const { lines, entries } = parse(text);
  const at = entries.length > 0 ? entries[0].line - 1 : lines.length;
  const head = [...lines.slice(0, at), `## ${version} (${date})`, "", body, ""];
  const out = [...head, ...lines.slice(at)].join("\n");
  const problems = check(out);
  if (problems.length > 0)
    throw new Error(`${version} would leave CHANGELOG.md not in shape:\n${problems.join("\n")}`);
  return { version, body, text: out };
}

export function setAppleVersion(source, version) {
  const found = source.match(MARKETING) ?? [];
  if (found.length !== 1)
    throw new Error(`${APPLE} has ${found.length} "MARKETING_VERSION" literals, not one`);
  return source.replaceAll(MARKETING, `$1${version}$2`);
}

function changeFiles(root) {
  const dir = join(root, "changes");
  if (!existsSync(dir)) return [];
  return readdirSync(dir)
    .filter((name) => name !== "README.md")
    .toSorted()
    .map((name) =>
      Object.assign(readChange(name, readFileSync(join(dir, name), "utf8")), { path: join(dir, name) }),
    );
}

const changeProblems = (f) => f.problems.map((p) => `changes/${f.name}: ${p}`);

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

// GitHub drops a bare <word> from a page, so a title keeps its angle brackets only inside backticks.
const escaped = (title) =>
  title
    .split("`")
    .map((part, i) => (i % 2 === 0 ? part.replaceAll("<", "\\<") : part))
    .join("`");

// Titles of the commits on main since the last release that ship something and brought no change file.
export function others(root, version) {
  const base = lastRelease(root, version);
  if (!base) return [];
  const range = `${base}..HEAD`;
  const log = (...args) => git(root, "log", "--first-parent", "--diff-merges=first-parent", ...args, range);
  const noted = new Set(log("--format=%H", "--", "changes").split("\n"));
  const out = [];
  for (const block of log("--reverse", "--format=%x01%H%x02%s%x02%b%x02", "--name-only")
    .split("\x01")
    .slice(1)) {
    const [hash, subject, body, names] = block.split("\x02");
    const files = names.split("\n").filter(Boolean);
    if (noted.has(hash) || !files.some((f) => SHIPS.test(f) && !QUIET.test(f))) continue;
    const merged = MERGE.exec(subject);
    const title = merged ? `${body.trim().split("\n")[0] || subject} (#${merged[1]})` : subject;
    out.push(escaped(title));
  }
  return out;
}

function plan(root, text) {
  const files = changeFiles(root);
  const problems = files.flatMap(changeProblems);
  if (problems.length > 0) throw new Error(problems.join("\n"));
  const today = process.env.RELEASE_DATE || new Date().toISOString().slice(0, 10);
  return { files, release: next(text, files, others(root, current(text)), today) };
}

function main(argv) {
  const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
  const file = join(root, "CHANGELOG.md");
  const text = readFileSync(file, "utf8");
  const [command, arg] = argv;
  if (command === "check") {
    const problems = check(text).map((p) => `CHANGELOG.md: ${p}`);
    problems.push(...changeFiles(root).flatMap(changeProblems));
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
  } else if (command === "next") {
    const { release } = plan(root, text);
    console.log(release ? `${release.version}\n\n${release.body}` : "Nothing to release.");
  } else if (command === "cut") {
    const { files, release } = plan(root, text);
    if (!release) return;
    const apple = setAppleVersion(readFileSync(join(root, APPLE), "utf8"), release.version);
    writeFileSync(file, release.text);
    writeFileSync(join(root, APPLE), apple);
    for (const f of files) rmSync(f.path);
    console.log(release.version);
  } else {
    throw new Error("usage: changelog.mjs check | version | notes [version] | next | cut");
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
