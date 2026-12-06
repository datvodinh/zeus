#!/usr/bin/env node
// Structure check (docs/engineering/structure.md, ADR 0006). No dependencies; reads tracked and new files from git.
//   node tools/structure/check.mjs            fail on any new problem
//   node tools/structure/check.mjs --update   shrink baseline.json to what is still over the limits
// baseline.json lists what was over the limits when the rules arrived. An entry may shrink or go, never grow or appear.
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const MAX_LINES = 500; // hand-written source file
const MAX_FILES = 15; // hand-written source files directly in one folder
const SOURCE = /\.(go|swift|ts|tsx|mjs|rs|py|css|proto|sh)$/;
// Generated code: a gen/ folder or .gen. in the name. Nothing else.
const GENERATED = /(^|\/)gen\/|\.gen\./;
// Not source: reference boards, fixtures and recorded streams.
const IGNORED = /^(design\/boards\/|design\/prototype\/|proto\/testdata\/)/;
// Pictures, video, fonts and archives. The repo keeps only the ones an app ships or the README shows.
const MEDIA =
  /\.(png|jpe?g|gif|webp|avif|heic|bmp|tiff?|svg|ico|icns|mov|mp4|m4v|webm|pdf|psd|fig|sketch|zip|ttf|otf|woff2?)$/i;
const MEDIA_HOMES = [
  /^apps\/apple\/[^/]+\/Resources\//, // the Apple apps' bundles
  /^apps\/client\/src\/assets\//, // the web app's bundle
  /^apps\/client\/public\//,
  /^apps\/landing\/public\//, // the landing page's screens and films
  /^apps\/desktop\/src-tauri\/icons\//,
  /^docs\/readme\//, // pictures the README shows
];
// The folders a repo root may hold. A new one is an ADR, not a drive-by.
const TOP = new Set([
  ".cargo",
  ".githooks",
  ".github",
  "apps",
  "contract",
  "crates",
  "deploy",
  "design",
  "docs",
  "e2e",
  "packages",
  "proto",
  "services",
  "sidecars",
  "tools",
]);

const root = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const baselinePath = join(root, "tools/structure/baseline.json");
const baseline = JSON.parse(readFileSync(baselinePath, "utf8"));
const update = process.argv.includes("--update");
const seed = process.argv.includes("--seed"); // used once, when the rules arrived: record everything over the limits

const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8", maxBuffer: 1 << 26 });
const files = [...new Set(git("ls-files", "--cached", "--others", "--exclude-standard").split("\n"))]
  .filter((f) => f && existsSync(join(root, f)))
  .toSorted((a, b) => (a < b ? -1 : a > b ? 1 : 0));

const isGenerated = (f) => GENERATED.test(f) || baseline.generated.some((p) => f.startsWith(p));
const isSource = (f) => SOURCE.test(f) && !IGNORED.test(f) && !isGenerated(f);
const lines = (f) => {
  const text = readFileSync(join(root, f), "utf8");
  return text === "" ? 0 : text.split("\n").length - (text.endsWith("\n") ? 1 : 0);
};
const warnOnly = (p) => baseline.warn_only.some((prefix) => p.startsWith(prefix));

const errors = [];
const warnings = [];
const report = (path, message) => (warnOnly(path) ? warnings : errors).push(`${path}: ${message}`);
const next = { ...baseline, files: {}, folders: {}, stubs: [] };

// 1. File length.
const sources = files.filter(isSource);
for (const f of sources) {
  const n = lines(f);
  if (n <= MAX_LINES) continue;
  const was = seed ? n : baseline.files[f];
  if (was === undefined) report(f, `${n} lines, the limit is ${MAX_LINES}. Split it by what it holds.`);
  else if (n > was)
    report(f, `grew from ${was} to ${n} lines. It is over the limit already: move code out, not in.`);
  if (was !== undefined) next.files[f] = Math.min(was, n);
}

// 2. Folder size.
const perFolder = new Map();
for (const f of sources) perFolder.set(dirname(f), (perFolder.get(dirname(f)) ?? 0) + 1);
for (const [dir, n] of perFolder) {
  if (n <= MAX_FILES) continue;
  const was = seed ? n : baseline.folders[dir];
  if (was === undefined) report(dir, `${n} source files, the limit is ${MAX_FILES}. Group them by feature.`);
  else if (n > was) report(dir, `grew from ${was} to ${n} source files. Put new files in a feature folder.`);
  if (was !== undefined) next.folders[dir] = Math.min(was, n);
}

// 3. No placeholder packages: a folder whose only source file is doc.go.
for (const [dir, n] of perFolder) {
  if (n !== 1 || !files.includes(`${dir}/doc.go`)) continue;
  if (seed || baseline.stubs.includes(dir)) next.stubs.push(dir);
  else report(dir, "holds only doc.go. A package appears when its code does.");
}

// 4. Generated code that is not named as generated. The baseline lists the ones waiting for their rename.
const stillGenerated = baseline.generated.filter((p) => files.some((f) => f.startsWith(p)));
next.generated = stillGenerated;
for (const f of files) {
  if (!SOURCE.test(f) || GENERATED.test(f) || IGNORED.test(f)) continue;
  if (baseline.generated.some((p) => f.startsWith(p))) continue;
  const head = readFileSync(join(root, f), "utf8").slice(0, 400);
  if (
    /Code generated .* DO NOT EDIT|^\W*DO NOT EDIT|@generated|auto-?generated by|Do not edit directly/m.test(
      head,
    )
  ) {
    report(f, "is generated but is not in a gen/ folder and has no .gen. in its name.");
  }
}

// 5. Top-level folders.
for (const top of new Set(files.filter((f) => f.includes("/")).map((f) => f.split("/")[0]))) {
  if (!TOP.has(top))
    errors.push(
      `${top}/: new top-level folder. Add it to docs/engineering/structure.md and this check in an ADR.`,
    );
}

// 6. Media only where an app ships it or the README shows it. Diagrams are Mermaid, designs are HTML.
for (const f of files) {
  if (MEDIA.test(f) && !MEDIA_HOMES.some((home) => home.test(f)))
    errors.push(
      `${f}: a picture, video, font or archive outside an app's resources. Draw diagrams as Mermaid and keep ` +
        `designs as HTML; screenshots and review pictures stay out of the repo (docs/engineering/structure.md, Media).`,
    );
}

const sorted = (o) => Object.fromEntries(Object.entries(o).toSorted(([a], [b]) => a.localeCompare(b)));

if (update || seed) {
  next.files = sorted(next.files);
  next.folders = sorted(next.folders);
  next.stubs.sort();
  writeFileSync(baselinePath, `${JSON.stringify(next, null, 2)}\n`);
  console.log(
    `baseline: ${Object.keys(next.files).length} files, ${Object.keys(next.folders).length} folders, ` +
      `${next.stubs.length} stubs, ${next.generated.length} generated paths still to fix`,
  );
}

const count = (o) => Object.keys(o).length;
const stale =
  count(baseline.files) -
  count(next.files) +
  count(baseline.folders) -
  count(next.folders) +
  baseline.stubs.length -
  next.stubs.length +
  baseline.generated.length -
  next.generated.length;
if (stale > 0 && !update && !seed) {
  errors.push(
    `tools/structure/baseline.json: ${stale} entries are fixed. Run \`mise run structure:update\` and commit it.`,
  );
}

for (const w of warnings) console.log(`warn  ${w}`);
for (const e of errors) console.error(`error ${e}`);
if (errors.length > 0) {
  console.error(`\nstructure: ${errors.length} problem(s). The rules are in docs/engineering/structure.md.`);
  process.exit(1);
}
console.log(
  `structure: ok (${sources.length} source files; ${count(next.files)} files and ${count(next.folders)} ` +
    `folders still on the baseline)`,
);
