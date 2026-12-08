#!/usr/bin/env node
// Comment and prose rules no language's linter has (docs/engineering/development.md, Comments). Lane `comments`.
// Judges only the lines a change adds, so the comments that predate a rule stay until someone edits them.
// Usage: comments.mjs --staged | comments.mjs [base]   (base defaults to origin/main; the working tree is compared)
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

const CAP = 3;
const root = execFileSync("git", ["rev-parse", "--show-toplevel"], { encoding: "utf8" }).trim();
const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8", maxBuffer: 1 << 28 });

const SKIP =
  /(^|\/)(node_modules|target|dist|build|gen|Derived)\/|\.gen\.\w+$|\.pb\.go$|^docs\/(audits|research|releases)\//;
const LINE = {
  "//": /\.(go|rs|ts|tsx|js|jsx|mjs|cjs|swift|kt|proto)$/,
  "#": /\.(py|sh|toml|ya?ml)$/,
  "--": /\.sql$/,
};
const BLOCK = /\.(go|rs|ts|tsx|js|jsx|mjs|cjs|swift|kt|proto|css)$/;
// A tool's instruction is not prose for a reader: it breaks a run rather than joining it.
const DIRECTIVE =
  /^(\/\/\s*(go:|nolint|swiftlint:|swift-format-ignore|oxlint-|eslint-|biome-ignore|@ts-|#region|#endregion)|#!|#\s*(noqa|shellcheck|type:|pyright:)|--\s*(\+goose|name:))/;
const JSX_COMMENT = /\{\s*\/\*/;
const NARRATION =
  /^\s*(\/\/|#|\*|--)\s*(added|removed|renamed|changed|updated|was previously|previously|used to|no longer)\b/i;
// Letters English never uses. Plain accents (café, naïve) are left out on purpose.
const NON_ENGLISH =
  /[Ạ-ỹĂăĐđƠơƯư\p{sc=Han}\p{sc=Hiragana}\p{sc=Katakana}\p{sc=Hangul}\p{sc=Cyrillic}\p{sc=Thai}\p{sc=Arabic}\p{sc=Hebrew}\p{sc=Devanagari}]/u;
const NON_ENGLISH_OK = "<!-- non-english-ok -->";
// A path on one person's machine. Placeholder and container users are not a person.
const HOME_PATH =
  /\/(?:home|Users)\/(?!(?:me|you|user|ubuntu|runner|root)\b)[A-Za-z0-9._-]+(?=[/\s`'")\]]|$)/;

const staged = process.argv[2] === "--staged";
let base = staged ? null : process.argv[2] || "origin/main";
if (base) {
  try {
    base = git("merge-base", base, "HEAD").trim();
  } catch {
    base = git("rev-list", "--max-parents=0", "HEAD").trim().split("\n").pop();
  }
}

// Per path, the line numbers this change adds, in the new file. One diff over the whole tree so a moved file is not all new.
const added = new Map();
{
  const diff = staged
    ? git("diff", "--cached", "-M", "-U0", "--no-color")
    : git("diff", "-M", "-U0", "--no-color", base);
  let current = null;
  let n = 0;
  for (const line of diff.split("\n")) {
    if (line.startsWith("+++ ")) {
      current = line.startsWith("+++ b/") ? line.slice(6) : null;
      if (current && !SKIP.test(current)) added.set(current, new Set());
      else current = null;
    } else if (current !== null && line.startsWith("@@")) {
      n = Number(/\+(\d+)/.exec(line)[1]);
    } else if (current !== null && line.startsWith("+")) {
      added.get(current).add(n++);
    }
  }
}

const read = (path) => (staged ? git("show", `:${path}`) : readFileSync(`${root}/${path}`, "utf8"));

function commentLines(path, lines) {
  const marker = Object.keys(LINE).find((m) => LINE[m].test(path));
  const block = BLOCK.test(path);
  const out = new Set();
  let inside = false;
  lines.forEach((raw, i) => {
    const s = raw.trim();
    if (inside) {
      out.add(i + 1);
      inside = !s.includes("*/");
    } else if (block && s.startsWith("/*")) {
      out.add(i + 1);
      inside = !s.slice(2).includes("*/");
    } else if (marker && s.startsWith(marker) && !DIRECTIVE.test(s)) {
      out.add(i + 1);
    }
  });
  return out;
}

function runs(numbers) {
  const grouped = [];
  for (const n of [...numbers].toSorted((a, b) => a - b)) {
    const last = grouped.at(-1);
    if (last && n === last.at(-1) + 1) last.push(n);
    else grouped.push([n]);
  }
  return grouped;
}

const problems = [];
const warnings = [];
for (const [path, lines] of added) {
  if (lines.size === 0) continue;
  let text;
  try {
    text = read(path).split("\n");
  } catch {
    continue; // deleted in the working tree
  }
  const at = (n) => text[n - 1] ?? "";
  const comments = commentLines(path, text);

  for (const run of runs(comments)) {
    if (run.length > CAP && run.some((n) => lines.has(n))) {
      problems.push(
        `${path}:${run[0]}  COMMENT001  ${run.length} comment lines in a row (cap ${CAP}): keep the why, move the rest to docs/`,
      );
    }
  }
  for (const n of lines) {
    if (/\.(tsx|jsx)$/.test(path) && JSX_COMMENT.test(at(n))) {
      problems.push(`${path}:${n}  JSX001  comment in markup: name a subcomponent or a variable instead`);
    }
    if (comments.has(n) && NARRATION.test(at(n))) {
      warnings.push(`${path}:${n}  NARRATE001  comment narrates the change; git already records it`);
    }
  }
  if (path.endsWith(".md")) {
    let fenced = false;
    text.forEach((line, i) => {
      if (/^\s*(```|~~~)/.test(line)) fenced = !fenced;
      if (!lines.has(i + 1)) return;
      const home = HOME_PATH.exec(line);
      if (home)
        problems.push(
          `${path}:${i + 1}  ABSPATH001  ${home[0]} is one person's machine: link relative, or name the place by its role`,
        );
      if (fenced || line.includes(NON_ENGLISH_OK)) return;
      const hit = NON_ENGLISH.exec(line.replaceAll(/`[^`]*`/g, ""));
      if (hit)
        problems.push(
          `${path}:${i + 1}  DOC001  non-English text (${hit[0]}): docs are English; put data in \`code\` or add ${NON_ENGLISH_OK}`,
        );
    });
  }
}

for (const w of warnings) console.log(`  warn  ${w}`);
for (const p of problems) console.log(`  ${p}`);
process.exit(problems.length ? 1 : 0);
