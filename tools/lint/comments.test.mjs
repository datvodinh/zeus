import assert from "node:assert/strict";
import { test } from "node:test";
import { repo } from "../testkit/fixture.mjs";

const four = (mark) => `${[1, 2, 3, 4].map((n) => `${mark} why, line ${n}`).join("\n")}\n`;
const three = (mark) => `${[1, 2, 3].map((n) => `${mark} why, line ${n}`).join("\n")}\n`;

function seeded(files = {}) {
  const r = repo({ "README.md": "# repo\n", ...files });
  r.commit("first");
  return r;
}

// Stages everything first: the lint reads the diff against the base, and a file git does not track is not in it.
function lint(r, ...args) {
  r.git("add", "-A");
  const out = r.node("lint/comments.mjs", args);
  const found = out.stdout
    .split("\n")
    .filter(Boolean)
    .map((l) =>
      l
        .trim()
        .split(/\s{2,}/)
        .slice(0, 2)
        .join(" "),
    );
  return { ...out, found };
}

function finds(files, ...want) {
  const r = seeded();
  r.write(files);
  const out = lint(r);
  assert.deepEqual(out.found, want, out.out);
  assert.equal(out.code, want.some((w) => !w.startsWith("warn")) ? 1 : 0);
  return out;
}

test("four comment lines in a row are refused and three are not, in every comment style", () => {
  const out = finds(
    {
      "broker/a.go": `package a\n\n${four("//")}func A() {}\n`,
      "broker/ok.go": `package a\n\n${three("//")}func A() {}\n`,
      "worker/sandbox/a.py": four("#"),
      "worker/sandbox/ok.py": three("#"),
      "deploy/a.sh": `#!/bin/sh\n${four("#")}`,
      "deploy/compose.yaml": four("#"),
      "mise.toml": four("#"),
      "shared/db/q.sql": four("--"),
      "apps/pwa/a.ts": four("//"),
      "apps/apple/a.swift": four("//"),
      "apps/shared/a.rs": four("//"),
      "proto/a.proto": four("//"),
    },
    "apps/apple/a.swift:1 COMMENT001",
    "apps/pwa/a.ts:1 COMMENT001",
    "apps/shared/a.rs:1 COMMENT001",
    "broker/a.go:3 COMMENT001",
    "deploy/a.sh:2 COMMENT001",
    "deploy/compose.yaml:1 COMMENT001",
    "mise.toml:1 COMMENT001",
    "proto/a.proto:1 COMMENT001",
    "shared/db/q.sql:1 COMMENT001",
    "worker/sandbox/a.py:1 COMMENT001",
  );
  assert.match(out.stdout, /broker\/a\.go:3 {2}COMMENT001 {2}4 comment lines in a row \(cap 3\)/);
});

test("a block comment counts every line it spans, and joins the line comments around it", () => {
  finds(
    {
      "apps/pwa/a.ts": "/*\n * one\n * two\n */\nexport {};\n",
      "apps/pwa/b.css": "/* one\n   two\n   three\n   four */\n.a { top: 0; }\n",
      "apps/pwa/c.ts": "// one\n/* two */\n// three\n/* four */\nexport {};\n",
      "apps/pwa/ok.ts": "/* one */\nexport const a = 1; /* not a comment line */\n/*\n two\n*/\n",
      "worker/sandbox/ok.py": '"""\nA docstring\nis not\na comment.\n"""\n',
    },
    "apps/pwa/a.ts:1 COMMENT001",
    "apps/pwa/b.css:1 COMMENT001",
    "apps/pwa/c.ts:1 COMMENT001",
  );
});

test("code, a blank line or a tool's directive between comments starts a new run", () => {
  finds({
    "broker/a.go": "package a\n\n// one\n// two\n\n// three\n// four\nvar A = 1 // five\n// six\n",
    "broker/b.go":
      "// one\n// two\n// three\n//nolint:gosec // reason\n//go:generate x\n// four\npackage b\n",
    "worker/sandbox/a.py":
      "#!/usr/bin/env python\n# one\n# two\n# three\n# noqa: E501\n# type: ignore\n# four\n",
    "apps/pwa/a.ts":
      "// one\n// two\n// three\n// biome-ignore lint/x: reason\n// @ts-expect-error reason\n// four\n",
  });
});

test("a long comment that was already there is left alone until the change adds a line to it", () => {
  const r = seeded({
    "broker/a.go": `package a\n\n${four("//")}func A() {}\n`,
    "broker/b.go": `package b\n\n${three("//")}func B() {}\n`,
  });
  r.write({ "broker/a.go": `package a\n\n${four("//")}func A() {}\n\nfunc New() {}\n` });
  assert.deepEqual(lint(r).found, []);

  r.write({ "broker/a.go": `package a\n\n${four("//")}// a fifth\nfunc A() {}\n` });
  assert.deepEqual(lint(r).found, ["broker/a.go:3 COMMENT001"]);

  r.write({
    "broker/a.go": `package a\n\n${four("//")}func A() {}\n`,
    "broker/b.go": `package b\n\n${three("//")}// a fourth\nfunc B() {}\n`,
  });
  assert.deepEqual(lint(r).found, ["broker/b.go:3 COMMENT001"]);
});

test("a comment in JSX markup is refused on the line that adds it, in tsx and jsx only", () => {
  const markup =
    "export const A = () => (\n  <div>\n    {/* the header */}\n    { /* spaced */ }\n  </div>\n);\n";
  const out = finds(
    {
      "apps/pwa/app/a.tsx": markup,
      "apps/landing/b.jsx": markup,
      "apps/pwa/app/c.ts": "const a = {/* not markup */};\n",
    },
    "apps/landing/b.jsx:3 JSX001",
    "apps/landing/b.jsx:4 JSX001",
    "apps/pwa/app/a.tsx:3 JSX001",
    "apps/pwa/app/a.tsx:4 JSX001",
  );
  assert.match(out.stdout, /JSX001 {2}comment in markup: name a subcomponent or a variable instead/);
});

test("a comment that narrates the change is a warning, not a failure", () => {
  const out = finds(
    {
      "broker/a.go":
        "package a\n\n// Removed the old retry loop.\nvar A = 1\n// retries are added by the caller\nvar B = 2\n",
      "worker/sandbox/a.py": "# previously this slept\nx = 1\ny = 'no longer # a comment'\n",
    },
    "warn broker/a.go:3",
    "warn worker/sandbox/a.py:1",
  );
  assert.match(out.stdout, /NARRATE001 {2}comment narrates the change; git already records it/);
});

test("non-English text in a doc is refused, and a plain accent is not", () => {
  const out = finds(
    {
      "docs/a.md": "# A\n\nXin chào thế giới\nA café for the naïve.\nПривет\n日本語 and 한국어\n",
      "docs/ok.md":
        "The key is `Tiếng Việt`.\nTiếng Việt, kept on purpose <!-- non-english-ok -->\n\n```\nТекст in a code block\n```\n",
      "broker/a.go": "package a\n\n// chào: code comments are not judged for language\n",
    },
    "docs/a.md:3 DOC001",
    "docs/a.md:5 DOC001",
    "docs/a.md:6 DOC001",
  );
  assert.match(out.stdout, /docs\/a\.md:3 {2}DOC001 {2}non-English text \(ế\): docs are English/);
});

// Built at run time: a real-looking home path written here would stop the public snapshot (tools/publish/snapshot.sh).
const home = (top, user) => ["", top, user].join("/");

test("a path on one person's machine in a doc is refused, placeholders are not", () => {
  finds(
    {
      "docs/a.md": `Open ${home("Users", "alice")}/code/repo.\n\n\`\`\`sh\ncd ${home("home", "bob-1")}/x\n\`\`\`\n\`${home("Users", "carol")}\`\n`,
      "docs/ok.md":
        "/Users/me/x /home/user/x /home/runner/work /Users/you /home/ubuntu/ /root/x /Users/ /usr/home/\n",
      "broker/a.go": `package a\n\nconst P = "${home("Users", "alice")}/x"\n`,
    },
    "docs/a.md:1 ABSPATH001",
    "docs/a.md:4 ABSPATH001",
    "docs/a.md:6 ABSPATH001",
  );
});

test("generated code, build output and point-in-time docs are never judged", () => {
  finds({
    "shared/gen/a.go": four("//"),
    "apps/pwa/ui/a.gen.ts": four("//"),
    "shared/a.pb.go": four("//"),
    "apps/pwa/node_modules/x/a.ts": four("//"),
    "apps/pwa/dist/a.tsx": "<div>{/* x */}</div>\n",
    "apps/shared/target/a.rs": four("//"),
    "docs/audits/2026-01-01.md": `Xin chào thế giới ${home("Users", "alice")}/x\n`,
    "docs/research/a.md": "Привет\n",
    "docs/releases/a.md": "Привет\n",
  });
});

test("--staged judges the index, not the working tree", () => {
  const r = seeded();
  r.write({ "broker/a.go": `package a\n\n${four("//")}` });
  r.git("add", "-A");
  r.write({ "broker/a.go": "package a\n", "broker/b.go": `package b\n\n${four("//")}` });
  const out = r.node("lint/comments.mjs", ["--staged"]);
  assert.equal(out.code, 1);
  assert.match(out.stdout, /^ {2}broker\/a\.go:3 {2}COMMENT001/m);
  assert.doesNotMatch(out.stdout, /broker\/b\.go/);
});

test("the base is the argument: lines older than it are not judged", () => {
  const r = seeded();
  r.write({ "broker/a.go": `package a\n\n${four("//")}` });
  r.commit("second");
  r.git("tag", "base");
  r.write({ "broker/b.go": `package b\n\n${four("//")}` });
  r.commit("third");
  assert.deepEqual(lint(r, "base").found, ["broker/b.go:3 COMMENT001"]);
  assert.deepEqual(lint(r, "HEAD").found, []);
  assert.deepEqual(lint(r).found.length, 2, "with no origin/main the first commit is the base");
});

test("a moved file is not all new, and a deleted one is skipped", () => {
  const r = seeded({
    "broker/a.go": `package a\n\n${four("//")}func A() {}\n`,
    "broker/gone.go": four("//"),
  });
  r.git("mv", "broker/a.go", "broker/moved.go");
  r.remove("broker/gone.go");
  const out = lint(r);
  assert.deepEqual(out.found, []);
  assert.equal(out.code, 0);
});

test("a change with nothing to say passes in silence", () => {
  const r = seeded();
  assert.equal(lint(r).stdout, "");
  r.write({ "broker/a.go": "package a\n\n// why\nvar A = 1\n", "docs/a.md": "# Fine\n" });
  const out = lint(r);
  assert.equal(out.stdout, "");
  assert.equal(out.code, 0);
});
