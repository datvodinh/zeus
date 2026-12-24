#!/usr/bin/env node
// Uploads the iPhone app of a released version to TestFlight (docs/engineering/development.md, TestFlight): only when
// the owner says so, never as part of a release. testflight.mjs [<version>] [--check]: the newest version unless one
// is named; --check starts nothing.
import { execFileSync } from "node:child_process";
import { git, repoRoot, tryGit } from "../verify/lanes.mjs";

const gh = (root, ...args) => execFileSync("gh", args, { cwd: root, encoding: "utf8" });

function main(argv) {
  const options = argv.filter((a) => a.startsWith("-"));
  const versions = argv.filter((a) => !a.startsWith("-"));
  const unknown = options.find((a) => a !== "--check");
  if (unknown) throw new Error(`${unknown} is not an option; use --check`);
  if (versions.length > 1) throw new Error("Name one version");
  const root = repoRoot();
  git(root, "fetch", "-q", "--tags", "origin", "main");

  const newest = tryGit(root, "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*", "origin/main");
  const tag = versions[0] ? `v${versions[0].replace(/^v/, "")}` : newest;
  if (!tag || tryGit(root, "rev-parse", "-q", "--verify", `refs/tags/${tag}`) === undefined)
    throw new Error(`${tag ?? "No version"} is not released: mise run release makes one`);

  // run-name in testflight.yml: a build uploaded twice only gets a second number, so it is refused here.
  const fields = "status,conclusion,displayTitle,url";
  const run = JSON.parse(
    gh(root, "run", "list", "--workflow", "testflight.yml", "--limit", "40", "--json", fields),
  )
    .filter((r) => r.displayTitle === `testflight: ${tag}`)
    .find((r) => r.status !== "completed" || r.conclusion === "success");
  if (run)
    return console.log(`${tag} is ${run.status === "completed" ? "uploaded" : "uploading"}: ${run.url}`);

  if (argv.includes("--check"))
    return console.log(`Would upload ${tag}. Only when the owner asks for it: mise run testflight`);
  gh(root, "workflow", "run", "testflight.yml", "--ref", "main", "-f", `tag=${tag}`);
  console.log(`Started testflight.yml for ${tag}: gh run watch follows it.`);
}

try {
  main(process.argv.slice(2));
} catch (error) {
  console.error(error.message);
  process.exit(1);
}
