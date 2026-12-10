#!/usr/bin/env node
// Docs check (docs/engineering/development.md, "Docs").
//
//   node tools/docs/docs.mjs              links, anchors, placeholders GitHub would drop
//   node tools/docs/docs.mjs --diagrams   also parse every Mermaid block with the Mermaid CLI (needs Chrome)
//
// Diagrams are plain ```mermaid blocks, which GitHub draws. --diagrams parses each one with an old and a new
// Mermaid, because GitHub does not say which version it runs: a block both accept is safe there.
import { execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
// Audits and finished projects, as tools/docs/frozen.mjs keeps them.
const FROZEN = /^docs\/(audits\/(?!README\.md$)|projects\/finished\/(?!README\.md$))/;
const MERMAID_CLIS = ["@mermaid-js/mermaid-cli@10.9.1", "@mermaid-js/mermaid-cli@12.2.0"];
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
const blank = (s) => s.replaceAll(/[^\n]/g, " ");

function prose(text) {
  return text.replaceAll(/^(```|~~~)[\s\S]*?^\1[^\n]*$/gm, blank).replaceAll(/(`+)[\s\S]*?\1/g, blank);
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
      .replaceAll(/\[([^\]]*)\]\([^)]*\)/g, "$1")
      .replaceAll(/[^\p{L}\p{N}_\- ]/gu, "")
      .replaceAll(" ", "-");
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

  // A frozen page is never edited, so a link the rest of the docs moved away from is history there, not a defect.
  const links = FROZEN.test(page) ? [] : plain.matchAll(/!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g);
  for (const m of links) {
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
    diagrams.push({ source: m[1], where: at(m.index) });
  }
}

// Every request on the wire has a row in protocol.md, so a new one cannot ship unnamed.
const FRAMES = "proto/protocol/v1/frames.proto";
const PROTOCOL = "docs/product/infrastructure/protocol.md";
if (existsSync(join(root, FRAMES)) && existsSync(join(root, PROTOCOL))) {
  const oneof = readFileSync(join(root, FRAMES), "utf8").match(
    /message Request \{[\s\S]*?oneof params \{([\s\S]*?)\n {2}\}/,
  );
  const named = readFileSync(join(root, PROTOCOL), "utf8");
  for (const m of oneof?.[1].matchAll(/^\s+\w+ (\w+) = \d+;/gm) ?? []) {
    const method = m[1].replace("_", ".");
    if (!named.includes(`\`${method}\``))
      problems.push(`${PROTOCOL} does not name the request \`${method}\` (${FRAMES})`);
  }
}

if (process.argv.includes("--diagrams")) {
  const tmp = mkdtempSync(join(tmpdir(), "diagrams-"));
  const config = join(tmp, "puppeteer.json");
  const chrome = process.env.PUPPETEER_EXECUTABLE_PATH;
  writeFileSync(
    config,
    JSON.stringify({ args: ["--no-sandbox"], ...(chrome ? { executablePath: chrome } : {}) }),
  );
  const input = join(tmp, "diagram.mmd");
  const output = join(tmp, "diagram.svg");
  for (const d of diagrams) {
    writeFileSync(input, d.source);
    for (const cli of MERMAID_CLIS) {
      rmSync(output, { force: true });
      try {
        execFileSync("npx", ["-y", cli, "-q", "-p", config, "-i", input, "-o", output], {
          cwd: tmp,
          stdio: "pipe",
        });
        if (!existsSync(output) || readFileSync(output, "utf8").includes("Syntax error in text"))
          throw new Error("no diagram drawn");
        console.log(`ok ${d.where} (${cli})`);
      } catch (err) {
        const why = String(err.stderr || err.message)
          .split("\n")
          .filter(Boolean)
          .slice(0, 4)
          .join(" ");
        problems.push(`${d.where} Mermaid block does not draw with ${cli}: ${why}`);
      }
    }
  }
  rmSync(tmp, { recursive: true, force: true });
}

for (const p of problems) console.error(p);
console.log(`${pages.length} pages, ${diagrams.length} diagrams, ${problems.length} problems`);
process.exit(problems.length ? 1 : 0);
