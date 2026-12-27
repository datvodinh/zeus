// A `mise` that writes down in $RAN the rules and tasks it is asked for, and fails those that hold $BREAK, or $ONCE at
// first.
export const MISE = `#!${process.execPath}
const fs = require("node:fs");
const [kind, ...args] = process.argv.slice(2);
const ran = process.env.RAN;
const fails = (n) => {
  const { BREAK, ONCE } = process.env;
  const again = ONCE && fs.readFileSync(ran, "utf8").split(ONCE).length > 2;
  return (BREAK && n.includes(BREAK)) || (ONCE && n.includes(ONCE) && !again);
};
if (kind === "exec") {
  fs.appendFileSync(ran, "rule " + args.at(-1) + "\\n");
  process.exit(fails(args.at(-1)) ? 1 : 0);
}
if (args[0] === "--dry-run") {
  const files = require("node:child_process").execSync("git ls-files -co --exclude-standard | xargs cat", { encoding: "utf8" });
  const hash = (text) => require("node:crypto").createHash("sha256").update(text).digest("hex");
  const known = (process.env.KNOWN ?? "").split(" ");
  for (const task of args.slice(2).filter((a) => a !== ":::"))
    console.log(JSON.stringify({ task, cache_key: known.includes(task) ? "known" : hash(task + files) }));
  process.exit(0);
}
const at = args.indexOf("--report-file") + 1;
if (process.env.DURING) require("node:child_process").execSync(process.env.DURING);
const names = args.slice(at + 1).filter((a) => a !== ":::");
fs.appendFileSync(ran, names.map((n) => n + "\\n").join(""));
const tasks = names.map((name) => ({ name, status: fails(name) ? "failed" : "passed" }));
for (const { name, status } of tasks) if (status === "failed") console.log("[" + name + "] --- FAIL: TestBroken");
fs.writeFileSync(args[at], JSON.stringify({ tasks }));
process.exit(tasks.some((t) => t.status === "failed") ? 1 : 0);
`;
