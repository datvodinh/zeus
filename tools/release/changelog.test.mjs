import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";
import { bump, check, current, cut, newer, notes, SECTIONS, setAppleVersion } from "./changelog.mjs";

const ROOT = dirname(TOOLS);
const TOOL = "release/changelog.mjs";
const SWIFT =
  'let base: SettingsDictionary = [\n    "MARKETING_VERSION": "1.0",\n    "CURRENT_PROJECT_VERSION": "1",\n]\n';

const LOG = `# Changelog

What changed in each version.

## Unreleased

### iPhone, iPad and Mac

- The thread view groups an agent's calls on one line.

### Broker

- A chat message is posted once,
  even when the app sends it twice.

## 1.2.0 (2026-12-10)

The first one.

### Everywhere

- Projects, threads and the Inbox.

## 1.1.9 (2026-12-01)

### Daemon

- Signed self-update.
`;

const without = (text, from, to) => text.replace(from, to);

test("the repo's own changelog is in shape and names a version", () => {
  const text = readFileSync(join(ROOT, "CHANGELOG.md"), "utf8");
  assert.deepEqual(check(text), []);
  assert.match(current(text), /^\d+\.\d+\.\d+$/);
});

test("the Apple project carries exactly one version literal for a release to rewrite", () => {
  const source = readFileSync(join(ROOT, "apps/apple/Project.swift"), "utf8");
  assert.match(setAppleVersion(source, "9.8.7"), /"MARKETING_VERSION": "9\.8\.7"/);
});

test("a well-formed changelog has no problems, and its version is the newest numbered heading", () => {
  assert.deepEqual(check(LOG), []);
  assert.equal(current(LOG), "1.2.0");
});

test("refused: a changelog that would release a wrong version or lose lines", () => {
  const cases = [
    [without(LOG, "# Changelog", "# Changes"), /starts with "# Changelog"/],
    [without(LOG, "## Unreleased", "## Next"), /first "## " heading is "## Unreleased"/],
    [without(LOG, "## 1.2.0 (2026-12-10)", "## v1.2.0 - 2026-12-10"), /a version heading reads/],
    [without(LOG, "## 1.2.0 (2026-12-10)", "## 1.2.0 (2026-13-40)"), /2026-13-40 is not a date/],
    [without(LOG, "## 1.1.9 (2026-12-01)", "## 1.2.0 (2026-12-01)"), /1\.2\.0 is not older than 1\.2\.0/],
    [without(LOG, "## 1.1.9 (2026-12-01)", "## 1.3.0 (2026-12-01)"), /1\.3\.0 is not older than 1\.2\.0/],
    [without(LOG, "## 1.1.9 (2026-12-01)", "## 1.1.9 (2026-12-11)"), /1\.1\.9 is dated after 1\.2\.0/],
    [without(LOG, "### Broker", "### Server"), /"Server" is not a section/],
    [without(LOG, "### Broker", "### Everywhere"), /"Everywhere" is out of order or twice/],
    [without(LOG, "- Signed self-update.", ""), /"Daemon" has no line under it/],
    [without(LOG, "### Daemon\n\n- Signed self-update.", "Nothing."), /1\.1\.9 says nothing/],
    [without(LOG, "- Signed self-update.", "Signed self-update."), /every line starts with "- "/],
    [without(LOG, "### Everywhere\n\n", ""), /a line goes under a section heading/],
    [without(LOG, "### Daemon", "#### Daemon"), /only "### <section>" headings/],
    [`${LOG}\n## Unreleased\n`, /"## Unreleased" comes once, first/],
    ["# Changelog\n\n## Unreleased\n", /no released version/],
  ];
  for (const [text, want] of cases) assert.match(check(text).join("\n"), want);
});

test("versions compare by number, not by text, and a bump resets what is under it", () => {
  assert.ok(newer("1.10.0", "1.9.9"));
  assert.ok(newer("2.0.0", "1.99.99"));
  assert.ok(!newer("1.2.3", "1.2.3"));
  assert.equal(bump("1.9.4", "patch"), "1.9.5");
  assert.equal(bump("1.9.4", "minor"), "1.10.0");
  assert.equal(bump("1.9.4", "major"), "2.0.0");
  assert.throws(() => bump("1.9.4", "huge"), /one of patch, minor, major/);
});

test("notes are one version's lines, and Unreleased by default", () => {
  assert.match(notes(LOG), /^### iPhone, iPad and Mac\n\n- The thread view/);
  assert.equal(notes(LOG, "1.1.9"), "### Daemon\n\n- Signed self-update.");
  assert.equal(notes(LOG, "1.2.0").split("\n")[0], "The first one.");
  assert.throws(() => notes(LOG, "9.9.9"), /has no "9\.9\.9"/);
});

test("a cut moves every Unreleased line under the next version and leaves Unreleased empty", () => {
  const next = cut(LOG, "minor", "2026-12-15");
  assert.equal(next.version, "1.3.0");
  assert.deepEqual(check(next.text), []);
  assert.equal(current(next.text), "1.3.0");
  assert.equal(notes(next.text), "");
  assert.equal(notes(next.text, "1.3.0"), notes(LOG));
  assert.equal(notes(next.text, "1.2.0"), notes(LOG, "1.2.0"));
  assert.match(next.text, /## Unreleased\n\n## 1\.3\.0 \(2026-12-15\)\n\n### iPhone, iPad and Mac\n/);
  assert.equal(
    cut(
      next.text.replace("## Unreleased\n", "## Unreleased\n\n### Broker\n\n- A fix.\n"),
      "patch",
      "2026-12-16",
    ).version,
    "1.3.1",
  );
});

test("refused: a cut with nothing to release, of a broken file, or on a date that is none", () => {
  const empty = cut(LOG, "minor", "2026-12-15").text;
  assert.throws(() => cut(empty, "patch", "2026-12-16"), /nothing to release/);
  assert.throws(() => cut(without(LOG, "### Broker", "### Server"), "patch", "2026-12-16"), /not in shape/);
  assert.throws(() => cut(LOG, "patch", "today"), /today is not a date/);
  assert.throws(() => cut(LOG, "patch", "2026-12-01"), /not in shape|dated after/);
});

test("refused: an Apple project with no version literal, or with two", () => {
  assert.throws(() => setAppleVersion("let x = 1\n", "1.3.0"), /has 0 "MARKETING_VERSION" literals/);
  assert.throws(() => setAppleVersion(SWIFT + SWIFT, "1.3.0"), /has 2 "MARKETING_VERSION" literals/);
});

test("every section name is one a heading can carry", () => {
  for (const name of SECTIONS) {
    const problems = check(without(LOG, "### Daemon", `### ${name}`));
    assert.ok(!problems.some((p) => p.includes("is not a section")), problems.join("\n"));
  }
});

function fixture() {
  const r = repo({ "CHANGELOG.md": LOG, "apps/apple/Project.swift": SWIFT });
  r.tool(TOOL);
  r.commit("start");
  const tool = (...args) =>
    r.run(process.execPath, [join(r.dir, "tools", TOOL), ...args], { env: { RELEASE_DATE: "2026-12-15" } });
  return { r, tool };
}

test("the command cuts the files a release commits: the changelog and the Apple version", () => {
  const { r, tool } = fixture();
  assert.equal(tool("check").code, 0);
  assert.equal(tool("version").stdout, "1.2.0\n");
  const out = tool("cut", "minor");
  assert.equal(out.code, 0, out.out);
  assert.equal(out.stdout, "1.3.0\n");
  assert.equal(tool("version").stdout, "1.3.0\n");
  assert.match(tool("notes", "1.3.0").stdout, /^### iPhone, iPad and Mac/);
  assert.match(
    readFileSync(join(r.dir, "apps/apple/Project.swift"), "utf8"),
    /"MARKETING_VERSION": "1\.3\.0"/,
  );
  assert.equal(r.git("status", "--porcelain").trim().split("\n").length, 2);
});

test("refused: the command changes no file when there is nothing to release or the Apple literal is gone", () => {
  const { r, tool } = fixture();
  r.write({ "apps/apple/Project.swift": "let x = 1\n" });
  r.commit("no literal");
  assert.equal(tool("check").code, 1);
  const out = tool("cut", "minor");
  assert.equal(out.code, 1);
  assert.match(out.stderr, /has 0 "MARKETING_VERSION" literals/);
  assert.equal(r.git("status", "--porcelain"), "");
  assert.equal(tool("cut", "huge").code, 1);
  assert.equal(tool("nope").code, 1);
});

test("pending lists what merged since the last release without a line, and skips what no one would notice", () => {
  const { r, tool } = fixture();
  assert.equal(tool("pending").stdout, "");
  r.write({ "broker/main.go": "package main\n" });
  r.commit("broker: a fix with no line");
  r.write({
    "docs/engineering/ci.md": "x\n",
    "broker/main_test.go": "package main\n",
    "e2e/go/a.go": "package e2e\n",
  });
  r.commit("docs and tests only");
  r.write({
    "apps/pwa/app/src/a.ts": "export {};\n",
    "CHANGELOG.md": LOG.replace("- A chat message", "- A new page.\n- A chat message"),
  });
  r.commit("web: a page, with its line");
  assert.match(tool("pending").stdout, /^[0-9a-f]+ broker: a fix with no line\n$/);

  r.git("tag", "v1.2.0");
  assert.equal(tool("pending").stdout, "");
  r.git("checkout", "-q", "-b", "side");
  r.write({ "worker/daemon/a.go": "package daemon\n" });
  r.commit("daemon: work on a branch");
  r.write({ "worker/daemon/b.go": "package daemon\n" });
  r.commit("daemon: more of it");
  r.git("checkout", "-q", "main");
  r.git("merge", "-q", "--no-ff", "-m", "Merge pull request #7", "side");
  assert.match(tool("pending").stdout, /^[0-9a-f]+ Merge pull request #7\n$/);
});
