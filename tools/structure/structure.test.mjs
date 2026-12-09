import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { lines, repo } from "../testkit/fixture.mjs";

const EMPTY = { warn_only: [], generated: [], files: {}, folders: {}, stubs: [] };

function fixture(files, baseline = {}) {
  const r = repo({ "broker/main.go": "package main\n", ...files });
  r.tool("structure/check.mjs");
  r.write({ "tools/structure/baseline.json": `${JSON.stringify({ ...EMPTY, ...baseline }, null, 2)}\n` });
  return r;
}

function check(r, ...args) {
  const out = r.run(process.execPath, [join(r.dir, "tools/structure/check.mjs"), ...args]);
  const errors = out.stderr.split("\n").filter((l) => l.startsWith("error "));
  return { ...out, errors };
}

function folder(dir, count, name = (i) => `f${i}.go`) {
  return Object.fromEntries(Array.from({ length: count }, (_, i) => [`${dir}/${name(i)}`, "package x\n"]));
}

function passes(r) {
  const out = check(r);
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /^structure: ok \(/m);
  return out;
}

function refuses(r, ...patterns) {
  const out = check(r);
  assert.equal(out.code, 1, out.out);
  assert.equal(out.errors.length, patterns.length, out.stderr);
  for (const [i, pattern] of patterns.entries()) assert.match(out.errors[i], pattern);
  assert.match(out.stderr, new RegExp(`structure: ${patterns.length} problem\\(s\\)`));
  return out;
}

test("a tree inside every limit passes and says how many source files it read", () => {
  const out = passes(fixture({ "broker/a.go": lines(500), "docs/x.md": lines(900) }));
  assert.match(out.stdout, /structure: ok \(3 source files; 0 files and 0 folders still on the baseline\)/);
});

test("a source file of 501 lines is refused and one of 500 is not", () => {
  refuses(
    fixture({ "broker/big.go": lines(501), "broker/ok.go": lines(500) }),
    /^error broker\/big\.go: 501 lines, the limit is 500/,
  );
});

test("the line count ignores the final newline and counts a last line without one", () => {
  passes(fixture({ "broker/a.go": lines(500).trimEnd() }));
  refuses(fixture({ "broker/a.go": lines(501).trimEnd() }), /broker\/a\.go: 501 lines/);
});

test("every source extension is held to the line limit, and other files are not", () => {
  const exts = ["go", "swift", "ts", "tsx", "mjs", "rs", "py", "css", "proto", "sh"];
  const files = Object.fromEntries(exts.map((e) => [`apps/${e}/big.${e}`, lines(501)]));
  const r = fixture({
    ...files,
    "docs/big.md": lines(501),
    "apps/big.json": lines(501),
    "apps/big.sql": lines(501),
  });
  refuses(r, ...exts.toSorted().map((e) => new RegExp(`^error apps/${e}/big\\.${e}: 501 lines`)));
});

test("a test file is held to the line limit too", () => {
  refuses(
    fixture({
      "broker/a_test.go": lines(501),
      "tools/x/x.test.mjs": lines(501),
      "worker/sandbox/tests/test_a.py": lines(501),
    }),
    /broker\/a_test\.go: 501 lines/,
    /tools\/x\/x\.test\.mjs: 501 lines/,
    /worker\/sandbox\/tests\/test_a\.py: 501 lines/,
  );
});

test("a folder with 16 source files is refused and one with 15 is not", () => {
  refuses(
    fixture({ ...folder("shared/big", 16), ...folder("shared/ok", 15) }),
    /^error shared\/big: 16 source files, the limit is 15/,
  );
});

test("only files directly in the folder count, and files that are not source do not", () => {
  passes(
    fixture({
      ...folder("shared/a", 15),
      ...folder("shared/a/sub", 15),
      ...folder("shared/a", 5, (i) => `n${i}.md`),
    }),
  );
});

test("test files do not count toward the folder limit", () => {
  const tests = {
    ...folder("shared/a", 15),
    ...folder("shared/a", 5, (i) => `f${i}_test.go`),
    ...folder("apps/shared/x", 15, (i) => `f${i}.rs`),
    ...folder("apps/shared/x", 3, (i) => `f${i}_test.rs`),
    ...folder("apps/pwa/x", 15, (i) => `f${i}.ts`),
    ...folder("apps/pwa/x", 3, (i) => `f${i}.test.ts`),
    ...folder("apps/pwa/x", 3, (i) => `f${i}.test.tsx`),
    ...folder("tools/x", 15, (i) => `f${i}.mjs`),
    ...folder("tools/x", 3, (i) => `f${i}.test.mjs`),
    ...folder("worker/sandbox/tests", 15, (i) => `helper${i}.py`),
    ...folder("worker/sandbox/tests", 3, (i) => `test_${i}.py`),
  };
  passes(fixture(tests));
});

test("a file that only resembles a test name counts toward the folder limit", () => {
  const r = fixture({
    ...folder("shared/a", 15),
    "shared/a/latest.go": "package x\n",
    ...folder("worker/sandbox/tests", 15, (i) => `helper${i}.py`),
    "worker/sandbox/tests/contest_a.py": "x = 1\n",
  });
  refuses(r, /^error shared\/a: 16 source files/, /^error worker\/sandbox\/tests: 16 source files/);
});

test("a folder whose only source file is doc.go is refused", () => {
  refuses(
    fixture({ "broker/empty/doc.go": "// Package empty.\npackage empty\n" }),
    /^error broker\/empty: holds only doc\.go/,
  );
});

test("doc.go beside real code, or beside a test, is fine", () => {
  passes(
    fixture({
      "broker/a/doc.go": "package a\n",
      "broker/a/a.go": "package a\n",
      "broker/b/doc.go": "package b\n",
      "broker/b/b_test.go": "package b\n",
    }),
  );
});

test("generated code outside gen/ and without .gen. in its name is refused", () => {
  const r = fixture({
    "shared/a/types.pb.go": "// Code generated by protoc-gen-go. DO NOT EDIT.\npackage a\n",
    "shared/b/q.ts": "// @generated\nexport {};\n",
    "shared/c/q.py": "# auto-generated by tool\n",
    "shared/d/q.css": "/**\n * Do not edit directly, this file was auto-generated.\n */\n",
    "shared/e/q.sh": "#!/bin/sh\n# DO NOT EDIT\n",
  });
  refuses(
    r,
    /^error shared\/a\/types\.pb\.go: is generated but is not in a gen\/ folder/,
    /^error shared\/b\/q\.ts: is generated/,
    /^error shared\/c\/q\.py: is generated/,
    /^error shared\/d\/q\.css: is generated/,
    /^error shared\/e\/q\.sh: is generated/,
  );
});

test("generated code named as generated is fine, at any length and in any number", () => {
  const head = "// Code generated by sqlc. DO NOT EDIT.\n";
  passes(
    fixture({
      "shared/gen/big.go": head + lines(900),
      "apps/pwa/ui/contract.gen.ts": head + lines(900),
      ...folder("shared/db/gen/store", 30),
      "shared/a/readme.go": `package a\n${lines(300)}// the marker "Code generated x DO NOT EDIT" past the head is prose\n`,
      "docs/x.md": "@generated\n",
    }),
  );
});

test("a picture, video, font or archive outside an app's resources is refused", () => {
  const media = [
    "docs/shot.png",
    "broker/logo.SVG",
    "design/board.pdf",
    "apps/pwa/app/src/font.woff2",
    "e2e/run.mp4",
    "x.zip",
  ];
  const r = fixture(Object.fromEntries(media.map((m) => [m, "x"])));
  const out = check(r);
  assert.equal(out.code, 1);
  assert.deepEqual(
    out.errors.map((e) => e.split(":")[0]).toSorted(),
    media.map((m) => `error ${m}`).toSorted(),
  );
  assert.match(out.errors[0], /a picture, video, font or archive outside an app's resources/);
});

test("media in the homes an app ships from or the README shows is fine", () => {
  passes(
    fixture({
      "apps/apple/App/Resources/Assets.xcassets/icon.png": "x",
      "apps/pwa/app/src/assets/logo.svg": "x",
      "apps/pwa/app/public/icon.ico": "x",
      "apps/landing/public/film.mp4": "x",
      "apps/pwa/desktop/src-tauri/icons/icon.icns": "x",
      "docs/readme/screen.png": "x",
    }),
  );
});

test("a new top-level folder is refused, and a new file at the root is not", () => {
  const r = fixture({ "scripts/run.sh": "#!/bin/sh\n", "notes.md": "x\n", "run.sh": "#!/bin/sh\n" });
  refuses(r, /^error scripts\/: new top-level folder\. Add it to docs\/engineering\/structure\.md/);
});

test("every folder the root may hold is accepted", () => {
  const tops = [
    ".githooks",
    ".github",
    "apps",
    "broker",
    "contract",
    "deploy",
    "design",
    "docs",
    "e2e",
    "proto",
    "project",
    "shared",
    "tools",
    "volumes",
    "worker",
  ];
  passes(fixture(Object.fromEntries(tops.map((t) => [`${t}/keep.md`, "x\n"]))));
});

test("reference boards and recorded streams are not source", () => {
  passes(
    fixture({
      "design/boards/big.css": lines(900),
      "proto/testdata/big.proto": `// @generated\n${lines(900)}`,
    }),
  );
});

test("an ignored file is not read, and a deleted tracked file is not missed", () => {
  const r = fixture({ ".gitignore": "out/\n", "out/big.go": lines(900), "broker/gone.go": lines(10) });
  r.commit();
  r.remove("broker/gone.go");
  passes(r);
});

test("an untracked file is checked like a committed one", () => {
  const r = fixture({});
  r.commit();
  r.write({ "broker/new.go": lines(501) });
  refuses(r, /broker\/new\.go: 501 lines/);
});

test("a file on the baseline may stay or shrink, and may not grow", () => {
  const baseline = { files: { "broker/old.go": 600 } };
  passes(fixture({ "broker/old.go": lines(600) }, baseline));
  const out = passes(fixture({ "broker/old.go": lines(550) }, baseline));
  assert.match(out.stdout, /1 files and 0 folders still on the baseline/);
  refuses(
    fixture({ "broker/old.go": lines(601) }, baseline),
    /^error broker\/old\.go: grew from 600 to 601 lines/,
  );
});

test("a folder on the baseline may stay or shrink, and may not grow", () => {
  const baseline = { folders: { "shared/old": 18 } };
  passes(fixture(folder("shared/old", 18), baseline));
  passes(fixture(folder("shared/old", 16), baseline));
  refuses(fixture(folder("shared/old", 19), baseline), /^error shared\/old: grew from 18 to 19 source files/);
});

test("a baseline entry never covers a neighbour", () => {
  const r = fixture(
    { "broker/old.go": lines(600), "broker/other.go": lines(600) },
    { files: { "broker/old.go": 600 } },
  );
  refuses(r, /^error broker\/other\.go: 600 lines/);
});

test("a baseline entry that is fixed must be removed with --update", () => {
  const r = fixture(
    { "broker/old.go": lines(400), ...folder("shared/old", 15), "shared/kept/doc.go": "package kept\n" },
    {
      files: { "broker/old.go": 600 },
      folders: { "shared/old": 18 },
      stubs: ["shared/kept", "shared/gone"],
      generated: ["shared/sqlc/"],
    },
  );
  refuses(
    r,
    /^error tools\/structure\/baseline\.json: 4 entries are fixed\. Run `mise run structure:update`/,
  );

  const out = check(r, "--update");
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /baseline: 0 files, 0 folders, 1 stubs, 0 generated paths still to fix/);
  assert.deepEqual(JSON.parse(readFileSync(join(r.dir, "tools/structure/baseline.json"), "utf8")), {
    ...EMPTY,
    stubs: ["shared/kept"],
  });
  passes(r);
});

test("--update lowers a baseline entry to the new size and never adds or raises one", () => {
  const r = fixture(
    { "broker/old.go": lines(550), "broker/grown.go": lines(700), "broker/new.go": lines(600) },
    { files: { "broker/old.go": 600, "broker/grown.go": 650 } },
  );
  const out = check(r, "--update");
  assert.equal(out.code, 1);
  assert.deepEqual(JSON.parse(readFileSync(join(r.dir, "tools/structure/baseline.json"), "utf8")).files, {
    "broker/grown.go": 650,
    "broker/old.go": 550,
  });
  refuses(r, /broker\/grown\.go: grew from 650 to 700/, /broker\/new\.go: 600 lines/);
});

test("a baseline stub and a baseline generated path are let through", () => {
  const r = fixture(
    {
      "shared/stub/doc.go": "package stub\n",
      "shared/sqlc/q.go": `// Code generated by sqlc. DO NOT EDIT.\n${lines(900)}`,
    },
    { stubs: ["shared/stub"], generated: ["shared/sqlc/"] },
  );
  passes(r);
});

test("a warn-only path reports its problem as a warning and passes", () => {
  const r = fixture(
    { "apps/old/big.ts": lines(501), ...folder("apps/old/many", 16) },
    { warn_only: ["apps/old/"] },
  );
  const out = passes(r);
  assert.match(out.stdout, /^warn {2}apps\/old\/big\.ts: 501 lines/m);
  assert.match(out.stdout, /^warn {2}apps\/old\/many: 16 source files/m);
});

test("warn-only never softens media or a new top-level folder", () => {
  const r = fixture({ "extra/shot.png": "x" }, { warn_only: ["extra/"] });
  const out = check(r);
  assert.equal(out.code, 1);
  assert.equal(out.errors.length, 2);
});

test("a baseline that is not JSON stops the check", () => {
  const r = fixture({});
  r.write({ "tools/structure/baseline.json": "{ not json" });
  const out = check(r);
  assert.notEqual(out.code, 0);
  assert.doesNotMatch(out.stdout, /structure: ok/);
});
