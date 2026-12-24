#!/usr/bin/env node
// The Go end-to-end suite (mise run e2e:go), four packages at a time. A few tests that failed run once more, alone:
// other work on the computer can stall one, and the other way to try again is the whole suite. What passed only then
// is named, because a test that does it often is worth fixing. Arguments go to `go test` in place of every package.
import { spawn } from "node:child_process";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { repoRoot } from "./lanes.mjs";

const MOST = 3;

// The failed tests by package, or nothing when more broke than that: too many, a build, a panic, a timeout.
export function again(output) {
  const out = new Map();
  let names = [];
  for (const line of output.split("\n")) {
    if (line.startsWith("panic: ")) return new Map();
    const name = /^--- FAIL: (\S+)/.exec(line)?.[1];
    if (name) names.push(name);
    const pkg = /^(ok|FAIL)\s+(\S+\/e2e(?:\/\S+)?)\s/.exec(line);
    if (pkg?.[1] === "FAIL") {
      if (names.length === 0) return new Map();
      out.set(pkg[2], names);
    }
    if (pkg) names = [];
  }
  const count = [...out.values()].flat().length;
  return count > MOST ? new Map() : out;
}

function goTest(args) {
  return new Promise((done) => {
    const run = spawn("go", ["test", "-count=1", "-timeout", "20m", ...args], {
      cwd: join(repoRoot(), "e2e/go"),
      stdio: ["ignore", "pipe", "inherit"],
    });
    let output = "";
    run.stdout.setEncoding("utf8");
    run.stdout.on("data", (text) => {
      output += text;
      process.stdout.write(text);
    });
    run.on("error", (error) => done({ code: 1, output: error.message }));
    run.on("close", (code) => done({ code: code ?? 1, output }));
  });
}

async function main(argv) {
  const first = await goTest(argv.length > 0 ? argv : ["-p", "4", "./..."]);
  if (first.code === 0) return 0;
  const failed = again(first.output);
  if (failed.size === 0) return 1;
  for (const [pkg, names] of failed) {
    console.log(`Once more, alone: ${names.join(", ")}`);
    const second = await goTest(["-run", `^(${names.join("|")})$`, pkg]);
    if (second.code !== 0) return 1;
    console.log(`Passed on the second try: ${names.join(", ")}`);
  }
  return 0;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href)
  process.exitCode = await main(process.argv.slice(2));
