#!/usr/bin/env node
// The full end-to-end tests of main, once a day (docs/engineering/ci.md, The daily run): the Linux suites here, the
// iPhone, iPad, Mac and Windows ones on GitHub. run.mjs [--force] | --report (what the last run found)
import { execFileSync, spawnSync } from "node:child_process";
import { closeSync, existsSync, mkdirSync, openSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { pathToFileURL } from "node:url";
import { covered, dispatches, runsOf, WHOLE } from "../verify/github.mjs";
import { git, ON_GITHUB, repoRoot, stateDir, uncommitted } from "../verify/lanes.mjs";

const POLL = Number(process.env.DAILY_POLL ?? 300) * 1000;
const LONGEST = 5 * 3600 * 1000;

// The names verify prints of what failed: a rule, a check or a group.
export function failures(log) {
  const rules = [...log.matchAll(/^verify\[rules\]: (\S+), FAILED/gm)].map((m) => `rule ${m[1]}`);
  return [...new Set([...rules, ...[...log.matchAll(/^(\/\/\S+) FAILED$/gm)].map((m) => m[1])])];
}

export function text(report) {
  if (!report) return "The daily run has not ended once yet.";
  const { ok, commit, passed, ended, log, failed, github } = report;
  const lines = [`${ok ? "Passed" : "FAILED"}: main at ${commit.slice(0, 8)}, ${ended}`];
  if (!ok) lines.push(passed ? `Last passed at ${passed.slice(0, 8)}` : "No daily run passed yet");
  for (const name of failed) lines.push(`  here: ${name}`);
  if (failed.length > 0) lines.push(`  the whole log: ${log}`);
  for (const { lane, conclusion, url } of github)
    if (conclusion !== "success") lines.push(`  GitHub: ${lane}, ${conclusion}${url ? `, ${url}` : ""}`);
  return lines.join("\n");
}

function here(root, log) {
  const out = openSync(log, "w");
  const args = ["tools/verify/verify.mjs", "--all", "--e2e"];
  const r = spawnSync("node", args, { cwd: root, stdio: ["ignore", out, out] });
  closeSync(out);
  const found = failures(readFileSync(log, "utf8"));
  return r.status === 0 ? [] : found.length > 0 ? found : ["verify"];
}

// Starts what no run covers yet, and gives a function that waits for the end of every lane.
function onGitHub(root, commit) {
  const started = new Date(Date.now() - 60_000).toISOString();
  const lanes = covered(root, ON_GITHUB, commit, WHOLE).map(({ lane, run }) => ({
    lane,
    url: run?.url,
    conclusion: run?.conclusion || "not ended",
  }));
  const missing = lanes.filter((l) => !l.url).map((l) => l.lane);
  for (const args of dispatches(missing, WHOLE))
    execFileSync("gh", [...args, "--ref", "main"], { cwd: root, stdio: "inherit" });

  const look = (l) => {
    const { workflow, covers } = WHOLE[l.lane];
    const mine = (r) => r.headBranch === "main" && r.createdAt >= started && covers.test(r.displayTitle);
    l.url ??= runsOf(root, [l.lane]).find((r) => r.workflow === workflow && mine(r))?.url;
    if (!l.url) return;
    const args = ["run", "view", l.url.split("/").at(-1), "--json", "conclusion", "--jq", ".conclusion"];
    l.conclusion = execFileSync("gh", args, { cwd: root, encoding: "utf8" }).trim() || "not ended";
  };
  return async () => {
    const until = Date.now() + LONGEST;
    for (;;) {
      const open = lanes.filter((l) => l.conclusion === "not ended");
      if (open.length === 0 || Date.now() > until) return lanes;
      for (const l of open) {
        try {
          look(l);
        } catch (error) {
          // GitHub did not answer: the next round asks again.
          console.error(error.message);
        }
      }
      if (open.some((l) => l.conclusion === "not ended")) await sleep(POLL);
    }
  };
}

async function main(argv) {
  const unknown = argv.find((a) => a !== "--force" && a !== "--report");
  if (unknown) throw new Error(`${unknown} is not an option; use --force or --report`);
  const root = repoRoot();
  const dir = join(stateDir(root), "daily");
  const file = join(dir, "last.json");
  const last = existsSync(file) ? JSON.parse(readFileSync(file, "utf8")) : undefined;
  if (argv.includes("--report")) {
    console.log(text(last));
    return last?.ok ?? true;
  }
  git(root, "fetch", "-q", "--tags", "origin", "main");
  const commit = git(root, "rev-parse", "HEAD");
  if (commit !== git(root, "rev-parse", "origin/main") || uncommitted(root).length > 0)
    throw new Error("The daily run tests main as it is on GitHub: use a folder with origin/main checked out");
  if (last?.commit === commit && !argv.includes("--force")) {
    console.log(`main has not changed since the last run. ${text(last)}`);
    return true;
  }
  mkdirSync(dir, { recursive: true });
  const log = join(dir, `${new Date().toISOString().slice(0, 10)}-${commit.slice(0, 8)}.log`);
  let ends;
  try {
    ends = onGitHub(root, commit);
  } catch (error) {
    // The suites here do not need GitHub, and the report says what is missing.
    ends = () => [{ lane: "no run started", conclusion: error.message.split("\n")[0] }];
  }
  const failed = here(root, log);
  const github = await ends();
  const ok = failed.length === 0 && github.every((l) => l.conclusion === "success");
  const report = {
    ok,
    commit,
    passed: ok ? commit : last?.passed,
    ended: new Date().toISOString(),
    log,
    failed,
    github,
  };
  writeFileSync(file, `${JSON.stringify(report, undefined, 2)}\n`);
  console.log(text(report));
  return ok;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    process.exitCode = (await main(process.argv.slice(2))) ? 0 : 1;
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
