#!/usr/bin/env node
// Starts a release of main (docs/engineering/development.md, Releases): shows what it would say, runs here the quick
// checks of everything since the last one, looks for the Mac and Windows runs on GitHub, then dispatches release.yml.
// start.mjs [--check] [--without-github]. --check starts nothing; --without-github releases without those runs.
import { execFileSync } from "node:child_process";
import { mkdirSync, readdirSync, rmSync } from "node:fs";
import { join } from "node:path";
import { state } from "../verify/github.mjs";
import { git, lastTag, repoRoot, stateDir, uncommitted } from "../verify/lanes.mjs";
import { parseArgs, verify } from "../verify/verify.mjs";

// Everything is tested from nothing once for each version: should a list of sources miss a file, it ends here. The
// folder is the version's own, so a release that is tried again goes on where it stopped.
function fresh(root, since) {
  const state = stateDir(root);
  const mine = `after-${since}`;
  mkdirSync(join(state, mine), { recursive: true });
  for (const old of readdirSync(state).filter((f) => f.startsWith("after-") && f !== mine))
    rmSync(join(state, old), { recursive: true });
  return join(state, mine);
}

function main(argv) {
  const unknown = argv.find((a) => a !== "--check" && a !== "--without-github");
  if (unknown) throw new Error(`${unknown} is not an option; use --check or --without-github`);
  const root = repoRoot();
  git(root, "fetch", "-q", "--tags", "origin", "main");
  const commit = git(root, "rev-parse", "HEAD");
  if (commit !== git(root, "rev-parse", "origin/main"))
    throw new Error("A release is cut from main as it is on GitHub: check out origin/main first");
  if (uncommitted(root).length > 0)
    throw new Error("There are files here that are not committed: a release has none");

  const next = execFileSync("node", [join(root, "tools/release/changelog.mjs"), "next"], {
    cwd: root,
    encoding: "utf8",
  });
  console.log(next);
  if (next.startsWith("Nothing to release")) return;
  const since = lastTag(root);
  if (!verify(root, { ...parseArgs([]), since }, commit, fresh(root, since)))
    throw new Error("Not released: fix what failed first");

  const open = state(root, since, commit).filter((s) => !s.passed);
  if (open.length > 0 && !argv.includes("--without-github"))
    throw new Error(
      `Not released: GitHub has not passed ${open.map((s) => s.lane).join(", ")} for these files. Run mise run verify:mac on a Mac for apple, or start the runs once with mise run verify:github --start, and release when they pass, or pass --without-github.`,
    );
  if (argv.includes("--check")) return console.log("Ready: mise run release starts it.");
  execFileSync("gh", ["workflow", "run", "release.yml", "--ref", "main"], { cwd: root, stdio: "inherit" });
  console.log("Started release.yml: gh run watch follows it.");
  console.log(
    "It leaves TestFlight alone: the iPhone app is uploaded only when the owner says so (mise run testflight).",
  );
}

try {
  main(process.argv.slice(2));
} catch (error) {
  console.error(error.message);
  process.exit(1);
}
