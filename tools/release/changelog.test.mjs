import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";
import {
  bump,
  check,
  current,
  newer,
  next,
  notes,
  readChange,
  SECTIONS,
  setAppleVersion,
} from "./changelog.mjs";

const ROOT = dirname(TOOLS);
const TOOL = "release/changelog.mjs";
const SWIFT =
  'let base: SettingsDictionary = [\n    "MARKETING_VERSION": "1.0",\n    "CURRENT_PROJECT_VERSION": "1",\n]\n';

const LOG = `# Changelog

What changed in each version.

## 1.2.0 (2026-12-10)

The first one.

### Everywhere

- Projects, threads and the Inbox.

### Other changes

- broker: a fix (#12)

## 1.1.9 (2026-12-01)

### Daemon

- Signed self-update.
`;

const FIX = "### Broker\n\n- A chat message is posted once,\n  even when the app sends it twice.\n";
const FEATURE =
  "### iPhone, iPad and Mac\n\n- A thread groups its calls on one line.\n\n### Broker\n\n- A new setting.\n";
const BREAKING =
  "### Broker\n\n- Environments are gone.\n\n### Upgrading\n\n- Run `mise run configure` once.\n";

const without = (text, from, to) => text.replace(from, to);
const change = (name, text) => {
  const c = readChange(name, text);
  assert.deepEqual(c.problems, [], name);
  return c;
};

test("the repo's own changelog and change files are in shape, and it names a version", () => {
  const text = readFileSync(join(ROOT, "CHANGELOG.md"), "utf8");
  assert.deepEqual(check(text), []);
  assert.match(current(text), /^\d+\.\d+\.\d+$/);
  for (const name of readdirSync(join(ROOT, "changes")).filter((n) => n !== "README.md"))
    assert.deepEqual(readChange(name, readFileSync(join(ROOT, "changes", name), "utf8")).problems, [], name);
});

test("the Apple project carries exactly one version literal for a release to rewrite", () => {
  const source = readFileSync(join(ROOT, "apps/apple/Project.swift"), "utf8");
  assert.match(setAppleVersion(source, "9.8.7"), /"MARKETING_VERSION": "9\.8\.7"/);
});

test("a well-formed changelog has no problems, and its version is the newest heading", () => {
  assert.deepEqual(check(LOG), []);
  assert.equal(current(LOG), "1.2.0");
  assert.equal(notes(LOG, "1.1.9"), "### Daemon\n\n- Signed self-update.");
  assert.equal(notes(LOG).split("\n")[0], "The first one.");
  assert.throws(() => notes(LOG, "9.9.9"), /has no 9\.9\.9/);
});

test("refused: a changelog that would release a wrong version or lose lines", () => {
  const cases = [
    [without(LOG, "# Changelog", "# Changes"), /starts with "# Changelog"/],
    [without(LOG, "## 1.2.0 (2026-12-10)", "## Unreleased"), /a version heading reads/],
    [without(LOG, "## 1.2.0 (2026-12-10)", "## 1.2.0 (2026-13-40)"), /2026-13-40 is not a date/],
    [without(LOG, "## 1.1.9 (2026-12-01)", "## 1.2.0 (2026-12-01)"), /1\.2\.0 is not older than 1\.2\.0/],
    [without(LOG, "## 1.1.9 (2026-12-01)", "## 1.3.0 (2026-12-01)"), /1\.3\.0 is not older than 1\.2\.0/],
    [without(LOG, "## 1.1.9 (2026-12-01)", "## 1.1.9 (2026-12-11)"), /1\.1\.9 is dated after 1\.2\.0/],
    [without(LOG, "### Daemon", "### Server"), /"Server" is not a section/],
    [without(LOG, "### Other changes", "### Everywhere"), /"Everywhere" is out of order or twice/],
    [without(LOG, "- Signed self-update.", ""), /"Daemon" has no line under it/],
    [without(LOG, "### Daemon\n\n- Signed self-update.", "Nothing."), /1\.1\.9 says nothing/],
    [without(LOG, "- Signed self-update.", "Signed self-update."), /every line starts with "- "/],
    [without(LOG, "### Daemon", "#### Daemon"), /only "### <section>" headings/],
    ["# Changelog\n\nNothing yet.\n", /no version/],
  ];
  for (const [text, want] of cases) assert.match(check(text).join("\n"), want);
});

test("versions compare by number, not by text, and a bump resets what is under it", () => {
  assert.ok(newer("1.10.0", "1.9.9"));
  assert.ok(newer("2.0.0", "1.99.99"));
  assert.ok(!newer("1.2.3", "1.2.3"));
  assert.equal(bump("1.9.4", "patch"), "1.9.5");
  assert.equal(bump("1.9.4", "minor"), "1.10.0");
});

test("a change file is named for its kind and holds lines under the sections", () => {
  const c = change("chat-send-once.fix.md", FIX);
  assert.equal(c.kind, "fix");
  assert.deepEqual(c.found.get("Broker"), [
    "- A chat message is posted once,\n  even when the app sends it twice.",
  ]);
  assert.equal(change("thread-lines.feature.md", FEATURE).found.size, 2);
  assert.equal(change("no-environments.breaking.md", BREAKING).kind, "breaking");
});

test("refused: a change file a release could not place", () => {
  const cases = [
    ["Thread Lines.feature.md", FEATURE, /is not named <words-with-dashes>\.<fix\|feature\|breaking>\.md/],
    ["thread-lines.md", FEATURE, /is not named/],
    ["thread-lines.minor.md", FEATURE, /is not named/],
    ["a.fix.md", "", /says nothing/],
    ["a.fix.md", "- A line with no section.\n", /a line goes under a section heading/],
    ["a.fix.md", "A sentence.\n\n### Broker\n\n- A line.\n", /every line starts with "- "/],
    ["a.fix.md", "### Server\n\n- A line.\n", /"Server" is not a section/],
    ["a.fix.md", "### Other changes\n\n- A line.\n", /"Other changes" is not a section/],
    ["a.fix.md", "### Daemon\n\n- A line.\n\n### Broker\n\n- A line.\n", /"Broker" is out of order or twice/],
    ["a.fix.md", "### Broker\n", /"Broker" has no line under it/],
    ["a.breaking.md", FIX, /is breaking and has no "### Upgrading"/],
  ];
  for (const [name, text, want] of cases)
    assert.match(readChange(name, text).problems.join("\n"), want, name);
});

test("the next version takes the largest kind, never moves its first number, and lists every line by section with the largest kinds first", () => {
  const fix = change("chat-send-once.fix.md", FIX);
  const feature = change("thread-lines.feature.md", FEATURE);
  const breaking = change("no-environments.breaking.md", BREAKING);
  assert.equal(next(LOG, [fix], [], "2026-12-15").version, "1.2.1");
  assert.equal(next(LOG, [fix, feature], [], "2026-12-15").version, "1.3.0");
  assert.equal(next(LOG, [feature, breaking, fix], [], "2026-12-15").version, "1.3.0");
  assert.equal(next(LOG, [breaking], [], "2026-12-15").version, "1.3.0");

  const out = next(LOG, [fix, feature], ["web: a page (#14)"], "2026-12-15");
  assert.deepEqual(check(out.text), []);
  assert.equal(current(out.text), "1.3.0");
  assert.equal(notes(out.text), out.body);
  assert.equal(notes(out.text, "1.2.0"), notes(LOG));
  assert.equal(
    out.body,
    [
      "### iPhone, iPad and Mac\n\n- A thread groups its calls on one line.",
      "### Broker\n\n- A new setting.\n- A chat message is posted once,\n  even when the app sends it twice.",
      "### Other changes\n\n- web: a page (#14)",
    ].join("\n\n"),
  );
  assert.match(out.text, /What changed in each version\.\n\n## 1\.3\.0 \(2026-12-15\)\n\n### iPhone/);
});

test("commits with no change file are a fix release of their titles, and nothing is no release", () => {
  const out = next(LOG, [], ["broker: a fix", "Thread view (#226)"], "2026-12-15");
  assert.equal(out.version, "1.2.1");
  assert.equal(out.body, "### Other changes\n\n- broker: a fix\n- Thread view (#226)");
  assert.equal(next(LOG, [], [], "2026-12-15"), undefined);
  assert.throws(() => next(LOG, [], ["x"], "2026-12-01"), /not in shape/);
});

test("refused: an Apple project with no version literal, or with two", () => {
  assert.throws(() => setAppleVersion("let x = 1\n", "1.3.0"), /has 0 "MARKETING_VERSION" literals/);
  assert.throws(() => setAppleVersion(SWIFT + SWIFT, "1.3.0"), /has 2 "MARKETING_VERSION" literals/);
});

test("every section name is one a change file can carry", () => {
  for (const name of SECTIONS) {
    const kind = name === "Upgrading" ? "breaking" : "fix";
    assert.deepEqual(readChange(`a.${kind}.md`, `### ${name}\n\n- A line.\n`).problems, []);
  }
});

function fixture(files = {}) {
  const r = repo({
    "CHANGELOG.md": LOG,
    "apps/apple/Project.swift": SWIFT,
    "changes/README.md": "# Changes\n",
    ...files,
  });
  r.tool(TOOL);
  r.commit("start");
  const tool = (...args) =>
    r.run(process.execPath, [join(r.dir, "tools", TOOL), ...args], { env: { RELEASE_DATE: "2026-12-15" } });
  return { r, tool };
}

test("the command cuts what a release commits: the changelog, the Apple version, and no change file left", () => {
  const { r, tool } = fixture();
  assert.equal(tool("check").code, 0);
  assert.equal(tool("version").stdout, "1.2.0\n");
  assert.equal(tool("next").stdout, "Nothing to release.\n");
  assert.equal(tool("cut").out, "");
  assert.equal(r.git("status", "--porcelain"), "");

  r.write({
    "changes/thread-lines.feature.md": FEATURE,
    "changes/chat-send-once.fix.md": FIX,
    "apps/pwa/app/a.ts": "",
  });
  r.commit("web: a page, with its change files");
  assert.match(tool("next").stdout, /^1\.3\.0\n\n### iPhone, iPad and Mac\n/);
  assert.equal(r.git("status", "--porcelain"), "");
  const out = tool("cut");
  assert.equal(out.code, 0, out.out);
  assert.equal(out.stdout, "1.3.0\n");
  assert.equal(tool("version").stdout, "1.3.0\n");
  assert.match(tool("notes").stdout, /^### iPhone, iPad and Mac/);
  assert.match(
    readFileSync(join(r.dir, "apps/apple/Project.swift"), "utf8"),
    /"MARKETING_VERSION": "1\.3\.0"/,
  );
  assert.deepEqual(readdirSync(join(r.dir, "changes")), ["README.md"]);
  assert.equal(tool("check").code, 0);

  r.commit("Release 1.3.0");
  r.git("tag", "v1.3.0");
  assert.equal(tool("cut").out, "");
});

test("refused: the command changes no file when a change file is malformed or the Apple literal is gone", () => {
  const { r, tool } = fixture({ "changes/Bad Name.md": FIX });
  assert.equal(tool("check").code, 1);
  const bad = tool("cut");
  assert.equal(bad.code, 1);
  assert.match(bad.stderr, /changes\/Bad Name\.md: is not named/);
  r.remove("changes/Bad Name.md");
  r.write({ "changes/a.fix.md": FIX, "apps/apple/Project.swift": "let x = 1\n" });
  r.commit("no literal");
  assert.equal(tool("check").code, 1);
  const out = tool("cut");
  assert.equal(out.code, 1);
  assert.match(out.stderr, /has 0 "MARKETING_VERSION" literals/);
  assert.equal(r.git("status", "--porcelain"), "");
  assert.ok(existsSync(join(r.dir, "changes/a.fix.md")));
  assert.equal(tool("nope").code, 1);
});

test("a commit that ships something with no change file is released under its title, a pull request under its own", () => {
  const { r, tool } = fixture();
  r.write({ "broker/main.go": "package main\n" });
  r.commit("broker: a fix with no file, for <host>");
  r.write({
    "docs/engineering/ci.md": "x\n",
    "broker/main_test.go": "package main\n",
    "apps/shared/client-core/src/fold_test.rs": "",
    "e2e/go/a.go": "package e2e\n",
    "tools/a.mjs": "",
    "mise.toml": "",
    "broker/mise.toml": "",
    "apps/pwa/app/mise.toml": "",
    "apps/landing/a.ts": "",
    "apps/apple/Shared/Tests/A.swift": "",
  });
  r.commit("docs, tests and tools only");
  r.write({
    "apps/pwa/app/src/a.ts": "export {};\n",
    "changes/a-page.feature.md": "### Web and desktop\n\n- A new page.\n",
  });
  r.commit("web: a page, with its change file");
  r.git("checkout", "-q", "-b", "side");
  r.write({ "worker/daemon/a.go": "package daemon\n" });
  r.commit("daemon: work on a branch");
  r.write({ "worker/daemon/b.go": "package daemon\n" });
  r.commit("daemon: more of it");
  r.git("checkout", "-q", "main");
  r.git(
    "merge",
    "-q",
    "--no-ff",
    "-m",
    "Merge pull request #7 from owner/side",
    "-m",
    "Daemon: two things at once",
    "side",
  );

  assert.equal(
    tool("next").stdout,
    [
      "1.3.0",
      "",
      "### Web and desktop",
      "",
      "- A new page.",
      "",
      "### Other changes",
      "",
      "- broker: a fix with no file, for \\<host>",
      "- Daemon: two things at once (#7)",
      "",
    ].join("\n"),
  );
  assert.equal(tool("cut").stdout, "1.3.0\n");
  r.commit("Release 1.3.0");
  r.git("tag", "v1.3.0");
  assert.equal(tool("next").stdout, "Nothing to release.\n");
  r.write({ "shared/a.go": "package shared\n" });
  r.commit("shared: a fix after the release");
  assert.equal(tool("cut").stdout, "1.3.1\n");
  assert.equal(tool("notes").stdout, "### Other changes\n\n- shared: a fix after the release\n");
});
