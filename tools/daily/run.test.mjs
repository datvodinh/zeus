import assert from "node:assert/strict";
import { chmodSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { repo, tempDir } from "../testkit/fixture.mjs";
import { failures, firstMachine, text, waitedEnough } from "./run.mjs";

// A `gh` that writes down what it is asked, and whose list has the runs of runs.json once their workflow was started.
const GH = `#!${process.execPath}
const fs = require("node:fs");
const at = (f) => require("node:path").join(__dirname, f);
const args = process.argv.slice(2);
if (process.env.OFFLINE) process.exit(1);
if (args[0] === "workflow") fs.appendFileSync(at("gh.log"), args.join(" ") + "\\n");
const started = fs.existsSync(at("gh.log")) ? fs.readFileSync(at("gh.log"), "utf8") : "";
const workflow = args[args.indexOf("--workflow") + 1];
const runs = JSON.parse(fs.readFileSync(at("runs.json"), "utf8"));
if (args[1] === "list")
  console.log(JSON.stringify(started.includes(workflow) ? runs.filter((r) => r.workflow === workflow) : []));
if (args[1] === "view") console.log(JSON.stringify(runs.find((r) => r.url.endsWith("/" + args[2]))));
`;
const VERIFY = `import { appendFileSync } from "node:fs";
if (process.env.BREAK) { console.log("//e2e/go:group:chat FAILED\\n--- FAIL: TestA"); process.exit(1); }
appendFileSync(process.env.RAN, process.argv.slice(2).join(" ") + "\\n");
`;

// A run without a conclusion still goes, on a machine it has had for longer than anybody waits.
const run = (workflow, displayTitle, conclusion) => ({
  workflow,
  displayTitle,
  conclusion,
  status: conclusion ? "completed" : "in_progress",
  jobs: [{ name: "build", status: "in_progress", conclusion: "", startedAt: "2000-01-01T00:00:00Z" }],
  createdAt: "2999-01-01T00:00:00Z",
  headBranch: "main",
  headSha: "0".repeat(40),
  url: `https://example.com/${workflow}`,
});

function seeded() {
  const origin = repo({ "tools/verify/verify.mjs": VERIFY, "a.md": "x\n" });
  origin.commit("first");
  const r = repo();
  r.git("remote", "add", "origin", origin.dir);
  const follow = () => {
    r.git("fetch", "-q", "origin", "main");
    r.git("reset", "-q", "--hard", "origin/main");
  };
  follow();
  const bin = tempDir();
  writeFileSync(join(bin, "gh"), GH);
  chmodSync(join(bin, "gh"), 0o755);
  const env = { PATH: `${bin}${delimiter}${process.env.PATH}`, RAN: join(bin, "ran"), DAILY_POLL: "0" };
  const read = (f) => (existsSync(join(bin, f)) ? readFileSync(join(bin, f), "utf8") : "");
  return Object.assign(r, {
    moves: () => {
      origin.write({ "a.md": `${Math.random()}\n` });
      origin.commit("next");
      follow();
    },
    runs: (apple = "success") => {
      const all = [
        run("apple.yml", "apple: the whole suite", apple),
        run("native.yml", "native: keeper desktop", "success"),
      ];
      writeFileSync(join(bin, "runs.json"), JSON.stringify(all));
    },
    daily: (args = [], more = {}) =>
      r.run("node", [new URL("run.mjs", import.meta.url).pathname, ...args], { env: { ...env, ...more } }),
    ran: () => read("ran"),
    asked: () => read("gh.log"),
  });
}

test("a day runs every suite here and on GitHub, and a day on which main did not change runs nothing", () => {
  const r = seeded();
  r.runs();
  const first = r.daily();
  assert.equal(first.code, 0, first.out);
  assert.match(first.stdout, /^Passed: main at/m);
  assert.equal(r.ran(), "--all --e2e\n");
  assert.match(r.asked(), /apple\.yml -f full=true -f pad=true --ref main/);
  assert.match(r.asked(), /native\.yml --ref main/);

  assert.match(r.daily().stdout, /main has not changed/);
  assert.equal(r.ran(), "--all --e2e\n");
});

test("what failed is kept for whoever fixes it, with the commit that passed last", () => {
  const r = seeded();
  r.runs();
  assert.equal(r.daily().code, 0);
  const passed = r.git("rev-parse", "--short=8", "HEAD").trim();

  r.moves();
  r.runs("failure");
  assert.equal(r.daily([], { BREAK: "1" }).code, 1);
  const report = r.daily(["--report"]);
  assert.equal(report.code, 1);
  assert.match(report.stdout, new RegExp(`FAILED[\\s\\S]*Last passed at ${passed}`));
  assert.match(report.stdout, /here: \/\/e2e\/go:group:chat/);
  assert.match(report.stdout, /GitHub: apple, failure, https:\/\/example\.com\/apple\.yml/);
});

test("without GitHub the suites here still run, and the report says that the others did not", () => {
  const r = seeded();
  r.runs();
  const out = r.daily([], { OFFLINE: "1" });
  assert.equal(out.code, 1);
  assert.equal(r.ran(), "--all --e2e\n");
  assert.match(out.stdout, /GitHub: no run started, Command failed/);
});

test("a run that had not ended is looked at again the next day, and is not started again once it has", () => {
  const r = seeded();
  r.runs("");
  assert.match(r.daily().stdout, /FAILED[\s\S]*GitHub: apple, not ended/);
  const asked = r.asked();

  r.runs("failure");
  const next = r.daily();
  assert.equal(next.code, 1);
  assert.match(next.stdout, /GitHub: apple, failure/);
  assert.match(r.daily().stdout, /main has not changed[\s\S]*apple, failure/);
  assert.equal(r.ran(), "--all --e2e\n");
  assert.equal(r.asked(), asked);
});

test("a commit is tested again while its run still goes, or when none was started", () => {
  for (const first of [{}, { OFFLINE: "1" }]) {
    const r = seeded();
    r.runs("");
    assert.equal(r.daily([], first).code, 1);
    assert.equal(r.daily().code, 1);
    assert.equal(r.ran(), "--all --e2e\n--all --e2e\n");
  }
});

const at = (hour) => Date.UTC(2026, 11, 30, 18) + hour * 3600 * 1000;

test("a run has five hours from its first machine on, however late that is, and a day has ten", () => {
  const job = (name, status, hour, conclusion = "") => {
    return { name, status, conclusion, startedAt: new Date(at(hour)).toISOString() };
  };
  const waiting = [
    job("plan", "completed", 0, "success"),
    job("check", "completed", 0, "skipped"),
    job("build", "queued", 0),
  ];
  assert.equal(firstMachine(waiting), undefined);
  assert.equal(waitedEnough(at(0), undefined, at(9)), false);
  assert.equal(waitedEnough(at(0), undefined, at(11)), true);

  const machine = firstMachine([...waiting, job("build", "in_progress", 5), job("build", "completed", 4)]);
  assert.equal(machine, at(4));
  assert.equal(waitedEnough(at(0), machine, at(8)), false);
  assert.equal(waitedEnough(at(0), machine, at(9.5)), true);
  assert.equal(waitedEnough(at(0), at(8), at(11)), true);
});

test("the daily run is of main alone", () => {
  const r = seeded();
  r.runs();
  r.write({ "b.txt": "x\n" });
  assert.match(r.daily().out, /origin\/main checked out/);
  assert.equal(r.asked(), "");
});

test("a report names each rule, check and group once", () => {
  const log = "verify[rules]: docs, FAILED (1 s): node x\n//a:b FAILED\nx\n//a:b FAILED\n";
  assert.deepEqual(failures(log), ["rule docs", "//a:b"]);
  assert.match(text(), /not ended once/);
});
