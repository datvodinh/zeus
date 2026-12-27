#!/usr/bin/env node
// One group of a suite, named by the mise task that runs it (e2e/go/mise.toml, project/mise.toml, apps/pwa/mise.toml):
// a package, `all` packages, or `chat-2of5`, every fifth test of one. group.mjs go [tag] | web
import { spawnSync } from "node:child_process";
import { mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, dirname, join } from "node:path";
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

function run(program, args, env = {}, cwd = ".") {
  const r = spawnSync(program, args, { cwd, stdio: "inherit", env: { ...process.env, ...env } });
  return r.status ?? 1;
}

function goTest({ name, part, of }, tag, dir) {
  const tags = tag ? ["-tags", tag] : [];
  if (of > 1) return partOf(name, part, of, tags, dir);
  const packages = name === "all" ? taggedPackages(".", tag).map((p) => `./${p}`) : [`./${name}`];
  if (packages.length === 0) throw new Error(`no package here has a test for ${tag}`);
  return ["go", ["test", "-count=1", "-timeout", "20m", "-p", "2", ...tags, ...packages]];
}

// The parts of a package run one program, which the first of them builds: `go test` would link it for each part twice,
// to list its tests and to run them.
function partOf(name, part, of, tags, dir) {
  const program = join(process.env.E2E_BIN_DIR ?? dir, `${basename(process.cwd())}-${name}.test`);
  const build = '[ -e "$0" ] || { go test -c -o "$0.new" "$@" && mv "$0.new" "$0"; }';
  if (run("flock", [`${program}.lock`, "sh", "-c", build, program, ...tags, `./${name}`]) !== 0)
    throw new Error(`${name}: its tests do not build`);
  const list = spawnSync(program, ["-test.list", "."], { cwd: name, encoding: "utf8" });
  if (list.status !== 0) throw new Error(list.stdout + list.stderr);
  const tests = slice(
    list.stdout.split("\n").filter((l) => /^(Test|Fuzz|Example)/.test(l)),
    part,
    of,
  );
  const only = `-test.run=^(${tests.join("|")})$`;
  return [program, ["-test.paniconexit0", "-test.count=1", "-test.timeout=20m", only], name];
}

function main([kind, tag]) {
  const group = parse(process.env.MISE_TASK_NAME);
  if (run(DATABASE, []) !== 0) return 1;
  const cover = mkdtempSync(join(tmpdir(), "e2e-openapi-"));
  const programs = mkdtempSync(join(tmpdir(), "e2e-tests-"));
  try {
    const { part, of } = group;
    const web = ["--trace", "off", "--workers=2", `--shard=${part}/${of}`, `--output=test-results/${part}`];
    const [program, args, cwd] =
      kind === "web"
        ? ["pnpm", ["--filter", "e2e-web", "exec", "playwright", "test", ...web]]
        : goTest(group, tag, programs);
    const code = run(program, args, { E2E_OPENAPI_COVER: cover }, cwd);
    if (code === 0 && drove(cover).length > 0) console.log(DROVE + drove(cover).join(" "));
    return code;
  } finally {
    for (const dir of [cover, programs]) rmSync(dir, { recursive: true, force: true });
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href)
  process.exitCode = main(process.argv.slice(2));
