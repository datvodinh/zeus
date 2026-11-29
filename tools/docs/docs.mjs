#!/usr/bin/env node
// Docs check and diagram renderer (docs/development.md, "Docs").
//
//   node tools/docs/docs.mjs            check: links, anchors, placeholders, diagrams up to date
//   node tools/docs/docs.mjs --render   draw every Mermaid block to docs/diagrams/<name>.png
//
// A diagram is written once, as a Mermaid block inside <details>, right under the picture drawn from it:
//
//   ![What the diagram shows](diagrams/name.png)
//
//   <details><summary>Diagram source (Mermaid)</summary>
//
//   ```mermaid
//   ...
//   ```
//
//   </details>
//
// The picture is what every reader sees (GitHub on the web and on the phone, editors, file viewers). The check
// needs no browser: it compares each block's hash with docs/diagrams/diagrams.json, which --render writes.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const manifestPath = join(root, "docs/diagrams/diagrams.json");
const MERMAID_CLI = "@mermaid-js/mermaid-cli@12.2.0";
// HTML that GitHub keeps. Anything else in angle brackets outside code is dropped from the page.
const HTML_OK = new Set([
  "br",
  "details",
  "summary",
  "img",
  "picture",
  "source",
  "kbd",
  "sub",
  "sup",
  "a",
  "p",
  "div",
]);

const pages = execFileSync("git", ["ls-files", "*.md"], { cwd: root, encoding: "utf8" })
  .split("\n")
  .filter(Boolean);
const problems = [];
const diagrams = [];

// Blanks out code so the prose checks never look inside it. Keeps line numbers.
function prose(text) {
  const blank = (s) => s.replace(/[^\n]/g, " ");
  return text.replace(/^(```|~~~)[\s\S]*?^\1[^\n]*$/gm, blank).replace(/(`+)[\s\S]*?\1/g, blank);
}

function lineOf(text, index) {
  return text.slice(0, index).split("\n").length;
}

function anchors(file) {
  const seen = new Map();
  const out = new Set();
  for (const m of prose(readFileSync(file, "utf8")).matchAll(/^#{1,6}[ \t]+(.*)$/gm)) {
    // prose() blanked inline code, so read the heading again from the file.
    const raw = readFileSync(file, "utf8").split("\n")[
      lineOf(prose(readFileSync(file, "utf8")), m.index) - 1
    ];
    const slug = raw
      .replace(/^#+\s+/, "")
      .trim()
      .toLowerCase()
      .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
      .replace(/[^\p{L}\p{N}_\- ]/gu, "")
      .replace(/ /g, "-");
    const n = seen.get(slug) ?? 0;
    seen.set(slug, n + 1);
    out.add(n === 0 ? slug : `${slug}-${n}`);
  }
  return out;
}

for (const page of pages) {
  const file = join(root, page);
  const text = readFileSync(file, "utf8");
  const plain = prose(text);
  const at = (index) => `${page}:${lineOf(text, index)}`;

  for (const m of plain.matchAll(/!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g)) {
    const url = m[1];
    if (/^[a-z][a-z0-9+.-]*:/i.test(url)) continue;
    const [path, anchor] = url.split("#");
    const target = path ? resolve(dirname(file), path) : file;
    if (!existsSync(target)) problems.push(`${at(m.index)} link to a missing file: ${url}`);
    else if (anchor && target.endsWith(".md") && statSync(target).isFile() && !anchors(target).has(anchor))
      problems.push(`${at(m.index)} link to a missing heading: ${url}`);
  }

  for (const m of plain.matchAll(/<([a-zA-Z][\w-]*)[^>\n]*>/g)) {
    if (plain[m.index - 1] === "\\" || HTML_OK.has(m[1].toLowerCase())) continue;
    problems.push(`${at(m.index)} ${m[0]} is dropped by GitHub: write \\<${m[1]}\\> or put it in backticks`);
  }

  for (const m of text.matchAll(/^```mermaid[^\n]*\n([\s\S]*?)^```/gm)) {
    const before = text.slice(0, m.index);
    const picture = before.match(
      /!\[([^\]]*)\]\((diagrams\/[\w-]+\.png)\)\s*<details>\s*<summary>[^\n]*<\/summary>\s*$/,
    );
    if (!picture) {
      problems.push(`${at(m.index)} Mermaid block without its picture above it (see tools/docs/docs.mjs)`);
      continue;
    }
    if (!picture[1].trim()) problems.push(`${at(m.index)} the diagram's picture has no description`);
    const png = relative(root, resolve(dirname(file), picture[2]));
    diagrams.push({
      png,
      source: m[1],
      hash: createHash("sha256").update(m[1]).digest("hex"),
      where: at(m.index),
    });
  }
}

const names = new Set();
for (const d of diagrams) {
  if (names.has(d.png)) problems.push(`${d.where} two diagrams use ${d.png}`);
  names.add(d.png);
}

if (process.argv.includes("--render")) {
  const tmp = mkdtempSync(join(tmpdir(), "diagrams-"));
  const config = join(tmp, "puppeteer.json");
  const chrome = process.env.PUPPETEER_EXECUTABLE_PATH;
  writeFileSync(
    config,
    JSON.stringify({ args: ["--no-sandbox"], ...(chrome ? { executablePath: chrome } : {}) }),
  );
  for (const d of diagrams) {
    const input = join(tmp, "diagram.mmd");
    writeFileSync(input, d.source);
    console.log(`draw ${d.png}`);
    execFileSync(
      "npx",
      [
        "-y",
        MERMAID_CLI,
        "-p",
        config,
        "-i",
        input,
        "-o",
        join(root, d.png),
        "-t",
        "neutral",
        "-b",
        "white",
        "-s",
        "2",
        "-q",
      ],
      { cwd: tmp, stdio: ["ignore", "ignore", "inherit"] },
    );
  }
  rmSync(tmp, { recursive: true, force: true });
  const manifest = Object.fromEntries(
    diagrams.map((d) => [d.png, d.hash]).sort(([a], [b]) => a.localeCompare(b)),
  );
  writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`);
} else {
  const manifest = existsSync(manifestPath) ? JSON.parse(readFileSync(manifestPath, "utf8")) : {};
  for (const d of diagrams) {
    if (!existsSync(join(root, d.png)))
      problems.push(`${d.where} ${d.png} is missing: mise run docs:diagrams`);
    else if (manifest[d.png] !== d.hash)
      problems.push(`${d.where} ${d.png} is older than its source: mise run docs:diagrams`);
  }
  for (const png of Object.keys(manifest)) {
    if (!names.has(png)) problems.push(`${png} is drawn from no page: delete it and mise run docs:diagrams`);
  }
}

for (const p of problems) console.error(p);
console.log(`${pages.length} pages, ${diagrams.length} diagrams, ${problems.length} problems`);
process.exit(problems.length ? 1 : 0);
