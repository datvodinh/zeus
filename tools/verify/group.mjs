#!/usr/bin/env node
// One group of a suite, named by the mise task that runs it (e2e/go/mise.toml, project/mise.toml, apps/pwa/mise.toml):
// a package, `all` packages, or `chat-2of5`, every fifth test of one. group.mjs go [tag] | web
import { spawnSync } from "node:child_process";
import { mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

export const DATABASE = join(dirname(fileURLToPath(import.meta.url)), "database.sh");
export const DROVE = "openapi-drove ";

export function parse(task) {
  const [, name, part, of] = /^(.+?)(?:-(\d+)of(\d+))?$/.exec(task.split(":").at(-1));
  return { name, part: Number(part ?? 1), of: Number(of ?? 1) };
}

const byText = (a, b) => (a < b ? -1 : 1);
export const slice = (tests, part, of) => tests.toSorted(byText).filter((_, i) => i % of === part - 1);

export function taggedPackages(dir, tag) {
  const build = new RegExp(`^//go:build .*\\b${tag}\\b`, "m");
  const files = readdirSync(dir, { recursive: true }).filter((f) => f.endsWith("_test.go"));
  const tagged = files.filter((f) => build.test(readFileSync(join(dir, f), "utf8")));
  return [...new Set(tagged.map((f) => dirname(f)))].toSorted(byText);
}

// What the brokers of the tests answered with success, one line for the check that every operation is driven: the
// line is kept with the group's output, so a group that is skipped still says it.
export function drove(dir) {
  const ops = new Set();
  for (const file of readdirSync(dir))
    for (const line of readFileSync(join(dir, file), "utf8").split("\n").filter(Boolean)) {
      const { listener, op, status, error } = JSON.parse(line);
      if (op && !error && status < 400) ops.add(`${listener}:${op}`);
    }
  return [...ops].toSorted(byText);
}

function run(program, args, env = {}) {
  const r = spawnSync(program, args, { stdio: "inherit", env: { ...process.env, ...env } });
  return r.status ?? 1;
}

function goArgs({ name, part, of }, tag) {
  const tags = tag ? ["-tags", tag] : [];
  const packages = name === "all" ? taggedPackages(".", tag).map((p) => `./${p}`) : [`./${name}`];
  if (packages.length === 0) throw new Error(`no package here has a test for ${tag}`);
  const args = ["test", "-count=1", "-timeout", "20m", "-p", "2", ...tags];
  if (of === 1) return [...args, ...packages];
  const list = spawnSync("go", ["test", ...tags, "-list", ".", ...packages], { encoding: "utf8" });
  if (list.status !== 0) throw new Error(list.stdout + list.stderr);
  const tests = slice(
    list.stdout.split("\n").filter((l) => /^(Test|Fuzz|Example)/.test(l)),
    part,
    of,
  );
  return [...args, "-run", `^(${tests.join("|")})$`, ...packages];
}

function main([kind, tag]) {
  const group = parse(process.env.MISE_TASK_NAME);
  if (run(DATABASE, []) !== 0) return 1;
  const cover = mkdtempSync(join(tmpdir(), "e2e-openapi-"));
  try {
    const { part, of } = group;
    const web = ["--trace", "off", "--workers=2", `--shard=${part}/${of}`, `--output=test-results/${part}`];
    const [program, args] =
      kind === "web"
        ? ["pnpm", ["--filter", "e2e-web", "exec", "playwright", "test", ...web]]
        : ["go", goArgs(group, tag)];
    const code = run(program, args, { E2E_OPENAPI_COVER: cover });
    if (code === 0 && drove(cover).length > 0) console.log(DROVE + drove(cover).join(" "));
    return code;
  } finally {
    rmSync(cover, { recursive: true, force: true });
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href)
  process.exitCode = main(process.argv.slice(2));
