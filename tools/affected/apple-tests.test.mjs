import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "affected/apple-tests.sh");
const SMOKE = ["SignInTests", "ProjectsTests", "ChatTests", "ThreadTests", "SettingsTests"];

const klass = (name, base = "AppCase") => `final class ${name}: ${base} {}\n`;

function tree() {
  return repo({
    "e2e/apple/Tests/AppCase.swift": "class AppCase: XCTestCase {}\n",
    "e2e/apple/Tests/Shots/ShotCase.swift": "class ShotCase: AppCase {}\nclass WorldCase: ShotCase {}\n",
    "e2e/apple/Tests/Shots/PhoneShotsTests.swift": klass("PhoneShotsTests", "WorldCase"),
    "e2e/apple/Tests/PhoneTests.swift": [
      "SignInTests",
      "ProjectsTests",
      "ChatTests",
      "InboxTests",
      "ThreadTests",
      "SettingsTests",
      "QuestionTests",
    ]
      .map((c) => klass(c))
      .join(""),
    "e2e/apple/Tests/MessagesTests.swift": klass("MessagesTests", "ShotCase"),
    "e2e/apple/Tests/Chat/MarkdownTests.swift": klass("MarkdownTests", "ShotCase"),
    "e2e/apple/Tests/Chat/KeyboardAway.swift": "extension AppCase {}\n",
    "e2e/apple/Tests/Threads/StepsTests.swift": klass("StepsTests"),
    "e2e/apple/Tests/Git/GitTests.swift": klass("GitTests", "ShotCase"),
  });
}

function picked(r, paths, ...args) {
  const out = spawnSync("bash", [SCRIPT, ...args, r.dir], {
    input: `${paths.join("\n")}\n`,
    encoding: "utf8",
  });
  assert.equal(out.status, 0, out.stderr);
  return out.stdout
    .split("\n")
    .filter(Boolean)
    .map((line) => line.replace(/^AppUITests\//, ""));
}

test("a changed test file runs the classes it holds and no other", () => {
  const r = tree();
  assert.deepEqual(picked(r, ["e2e/apple/Tests/Git/GitTests.swift"]), ["GitTests"]);
  assert.deepEqual(picked(r, ["e2e/apple/Tests/PhoneTests.swift"]).length, 7);
});

test("a helper in a folder runs that folder's classes; one at the top, a deleted file or the base runs the smoke set", () => {
  const r = tree();
  assert.deepEqual(picked(r, ["e2e/apple/Tests/Chat/KeyboardAway.swift"]), ["MarkdownTests"]);
  assert.deepEqual(picked(r, ["e2e/apple/Tests/AppCase.swift"]), SMOKE);
  assert.deepEqual(picked(r, ["e2e/apple/Tests/Gone/GoneTests.swift"]), SMOKE);
});

test("a feature folder runs the classes named after it, its test folder, its listed extras and the smoke set", () => {
  const r = tree();
  assert.deepEqual(picked(r, ["apps/apple/App/Sources/Features/Chat/Feed.swift"]), [
    "ChatTests",
    "MarkdownTests",
    "MessagesTests",
    "SignInTests",
    "ProjectsTests",
    "ThreadTests",
    "SettingsTests",
  ]);
  assert.deepEqual(picked(r, ["apps/apple/App/Sources/Features/Thread/Steps.swift"]), [
    "StepsTests",
    "ThreadTests",
    "SignInTests",
    "ProjectsTests",
    "ChatTests",
    "SettingsTests",
  ]);
  assert.deepEqual(picked(r, ["apps/apple/App/Sources/Features/Inbox/Row.swift"]), [
    "InboxTests",
    "QuestionTests",
    "MachineAccessTests",
    "SignInTests",
    "ProjectsTests",
    "ChatTests",
    "ThreadTests",
    "SettingsTests",
  ]);
  assert.deepEqual(picked(r, ["apps/apple/App/Sources/Features/Overview/Home.swift"]), SMOKE);
});

test("the feed that draws the chat and the threads runs the chat's and the threads' classes", () => {
  const r = tree();
  assert.deepEqual(picked(r, ["apps/apple/App/Sources/Feed/FeedRow.swift"]), [
    "ChatTests",
    "MarkdownTests",
    "MessagesTests",
    "SignInTests",
    "ProjectsTests",
    "ThreadTests",
    "SettingsTests",
    "StepsTests",
  ]);
});

test("the core, the wire types, shared Swift and the workflow run the smoke set", () => {
  const r = tree();
  for (const path of [
    "apps/shared/ffi/src/lib.rs",
    "proto/protocol/v1/thread.proto",
    "apps/apple/Shared/Sources/ClientKit/Client.swift",
    "apps/apple/Project.swift",
    ".github/workflows/apple.yml",
    "e2e/go/webstack/stack_test.go",
  ]) {
    assert.deepEqual(picked(r, [path]), SMOKE, path);
  }
});

test("docs and the Shared package's unit tests run nothing", () => {
  const r = tree();
  assert.deepEqual(
    picked(r, [
      "apps/apple/README.md",
      "docs/product/apps.md",
      "apps/apple/Shared/Tests/AppRulesTests/FeedTests.swift",
    ]),
    [],
  );
});

test("several paths give each class once", () => {
  const r = tree();
  const got = picked(r, [
    "e2e/apple/Tests/Git/GitTests.swift",
    "apps/apple/App/Sources/Features/Git/Diff.swift",
    "proto/x.proto",
  ]);
  assert.deepEqual(got, ["GitTests", ...SMOKE]);
});

test("--all prints every class, sorted, without the bases", () => {
  const r = tree();
  const got = picked(r, [], "--all");
  assert.equal(got.length, 12);
  assert.deepEqual(
    got,
    got.toSorted((a, b) => (a < b ? -1 : a > b ? 1 : 0)),
  );
  assert.ok(got.includes("PhoneShotsTests"));
  for (const base of ["AppCase", "ShotCase", "WorldCase"]) assert.ok(!got.includes(base), base);
});

test("every class of the smoke set and of the extras exists in the real suite", () => {
  const all = spawnSync("bash", [SCRIPT, "--all"], { encoding: "utf8" }).stdout;
  for (const name of [...SMOKE, "MessagesTests", "QuestionTests"])
    assert.ok(all.includes(`AppUITests/${name}\n`), name);
});
