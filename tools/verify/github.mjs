#!/usr/bin/env node
// What only a Mac or Windows can test, on GitHub (docs/engineering/ci.md, What GitHub still runs): says which runs
// the work needs and which one already covers it. github.mjs [--since <ref>] [--start]; --start dispatches each
// missing run once, for the pushed commit.
import { execFileSync } from "node:child_process";
import { pathToFileURL } from "node:url";
import { byLane, changed, digests, git, lastTag, ON_GITHUB, repoRoot, tryGit } from "./lanes.mjs";

// The title of a run says what it covered (run-name in each workflow); a run of one test class covers no lane.
export const RUNS = {
  apple: {
    workflow: "apple.yml",
    args: ["-f", "build_only=true"],
    covers: /^apple: (builds and quick checks|the change|the whole suite)$/,
  },
  keeper: { workflow: "native.yml", args: ["-f", "desktop=false"], covers: /^native:.* keeper\b/ },
  windows: { workflow: "native.yml", args: ["-f", "keeper=false"], covers: /^native:.* desktop\b/ },
};

// The daily run asks for every UI test, the iPad's too (tools/daily/run.mjs).
export const WHOLE = {
  ...RUNS,
  apple: {
    workflow: "apple.yml",
    args: ["-f", "full=true", "-f", "pad=true"],
    covers: /^apple: the whole suite$/,
  },
};

const gh = (root, ...args) => execFileSync("gh", args, { cwd: root, encoding: "utf8", maxBuffer: 1 << 26 });

// One dispatch for each workflow: the two lanes of native.yml go in the same run.
export function dispatches(lanes, table = RUNS) {
  const out = new Map();
  for (const lane of lanes) {
    const { workflow, args } = table[lane];
    out.set(workflow, out.has(workflow) ? [] : args);
  }
  return [...out].map(([workflow, args]) => ["workflow", "run", workflow].concat(args));
}

// The state of each lane: the run that tested these very files, on whatever commit it was started.
export function coverage(lanes, want, runs, digestOf, table = RUNS) {
  return lanes.map((lane) => {
    const { workflow, covers } = table[lane];
    const same = runs
      .filter((r) => r.workflow === workflow && covers.test(r.displayTitle))
      .filter((r) => r.conclusion === "success" || r.status !== "completed")
      .filter((r) => digestOf(r.headSha)?.get(lane) === want.get(lane));
    const run = same.find((r) => r.conclusion === "success") ?? same[0];
    return { lane, run, passed: run?.conclusion === "success" };
  });
}

export function lanesOnGitHub(root, since, commit) {
  const touched = byLane(root, changed(root, since, commit) ?? []);
  return ON_GITHUB.filter((l) => touched.has(l));
}

// The latest runs of the lanes' workflows, newest first.
export function runsOf(root, lanes) {
  const fields = "status,conclusion,createdAt,headBranch,headSha,displayTitle,url";
  return [...new Set(lanes.map((l) => RUNS[l].workflow))].flatMap((workflow) =>
    JSON.parse(gh(root, "run", "list", "--workflow", workflow, "--limit", "40", "--json", fields)).map((r) =>
      Object.assign(r, { workflow }),
    ),
  );
}

export function state(root, since, commit) {
  const lanes = lanesOnGitHub(root, since, commit);
  if (lanes.length === 0) return [];
  const states = covered(root, lanes, commit);
  const apple = states.find((s) => s.lane === "apple" && !s.passed);
  if (apple && onAMac(root, since, commit))
    Object.assign(apple, { run: { url: "built on a Mac of our own" }, passed: true });
  return states;
}

// Whether tools/verify/mac.sh passed for these very files, on this commit or on one of the latest before it.
function onAMac(root, since, commit) {
  const want = digests(root, commit).get("apple");
  const commits = git(root, "rev-list", "--max-count=40", `${since}..${commit}`).split("\n").filter(Boolean);
  return commits
    .filter((sha) => digests(root, sha).get("apple") === want)
    .some((sha) => {
      const args = ["api", `repos/{owner}/{repo}/commits/${sha}/status`, "--jq", ".statuses"];
      const statuses = JSON.parse(gh(root, ...args) || "[]");
      return statuses.some((s) => s.context === "apple-on-a-mac" && s.state === "success");
    });
}

export function covered(root, lanes, commit, table = RUNS) {
  const known = new Map();
  const digestOf = (sha) => {
    if (!known.has(sha))
      known.set(
        sha,
        tryGit(root, "cat-file", "-e", `${sha}^{commit}`) === undefined ? undefined : digests(root, sha),
      );
    return known.get(sha);
  };
  return coverage(lanes, digests(root, commit), runsOf(root, lanes), digestOf, table);
}

function main(argv) {
  const root = repoRoot();
  const commit = git(root, "rev-parse", "HEAD");
  const onMain = tryGit(root, "merge-base", "--is-ancestor", commit, "origin/main") !== undefined;
  const at = argv.indexOf("--since");
  const since = at >= 0 ? argv[at + 1] : onMain ? lastTag(root) : "origin/main";
  const states = state(root, since, commit);
  if (states.length === 0) return console.log(`Nothing since ${since} needs a Mac or Windows.`);
  for (const { lane, run, passed } of states)
    console.log(
      `${lane}: ${run ? `${passed ? "passed" : "running"}, ${run.url}` : "not tested for these files"}`,
    );
  const missing = states.filter((s) => !s.run).map((s) => s.lane);
  if (missing.length === 0) return;
  const branch = onMain ? "main" : git(root, "rev-parse", "--abbrev-ref", "HEAD");
  if (missing.includes("apple"))
    console.log("A Mac at hand does apple sooner than GitHub's: mise run verify:mac there, at this commit");
  if (!argv.includes("--start"))
    return console.log(
      "When the work is finished and pushed, start them once: mise run verify:github --start",
    );
  if (tryGit(root, "ls-remote", "origin", `refs/heads/${branch}`)?.split("\t")[0] !== commit)
    throw new Error(`origin/${branch} is not at this commit: push it first`);
  for (const args of dispatches(missing)) {
    gh(root, ...args, "--ref", branch);
    console.log(`Started: gh ${args.join(" ")} --ref ${branch}`);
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
