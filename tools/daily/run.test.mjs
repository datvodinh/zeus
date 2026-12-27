import assert from "node:assert/strict";
import { chmodSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { repo, tempDir } from "../testkit/fixture.mjs";
import { failures, text } from "./run.mjs";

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
if (args[1] === "view") console.log(runs.find((r) => r.url.endsWith("/" + args[2])).conclusion);
`;
const VERIFY = `import { appendFileSync } from "node:fs";
if (process.env.BREAK) { console.log("//e2e/go:group:chat FAILED\\n--- FAIL: TestA"); process.exit(1); }
appendFileSync(process.env.RAN, process.argv.slice(2).join(" ") + "\\n");
`;

const run = (workflow, displayTitle, conclusion) => ({
  workflow,
  displayTitle,
  conclusion,
  status: "completed",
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
