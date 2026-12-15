import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "rename/rename.sh");
// The script edits in place with GNU sed's `-i`, which the sed on a Mac reads differently.
const gnuSed = /GNU/.test(spawnSync("sed", ["--version"], { encoding: "utf8" }).stdout ?? "");
const hasJq = spawnSync("jq", ["--version"]).status === 0;
const skip = gnuSed && hasJq ? false : "needs GNU sed and jq";

const PROJECT_SWIFT = [
  'let prefix = Environment.bundleIdPrefix.getString(default: "io.example.old")',
  'let name = Environment.displayName.getString(default: "Old Name")',
  'let other = Environment.team.getString(default: "TEAM")',
  "",
].join("\n");

const STATEGIT = (name) =>
  `package stategit\n\nconst Folder = ".${name}"\n\nconst IntegrationBranch = "${name}/integration"\n`;

const BRIEF = (name) =>
  `package runner\n\nconst brief = "commit under .${name}/files/ for ${name}/integration; mail bold@${name}.example"\n`;

const LABEL = (label) => `package userservice\n\nconst Label = "${label}"\n`;

function fixture(product) {
  const r = repo({
    "product.json": JSON.stringify({
      name: "Old",
      goModule: "example.com/app",
      bundleIdPrefix: "io.example.old",
      displayName: "Old Name",
      ...product,
    }),
    "shared/go.mod": "module example.com/app/shared\n\ngo 1.25\n",
    "broker/go.mod": "module example.com/app/broker\n\nrequire example.com/app/shared v0.0.0\n",
    "broker/main.go":
      'package main\n\nimport "example.com/app/shared/db"\n\nconst site = "https://example.com/apps"\n',
    "apps/pwa/node_modules/x/a.go": 'import "example.com/app/shared/db"\n',
    "apps/apple/Project.swift": PROJECT_SWIFT,
    "shared/common/stategit/stategit.go": STATEGIT("old"),
    "broker/pkg/userservice/sh.go": LABEL("io.app.daemon"),
    "worker/run.go": BRIEF("old"),
    "docs/product/files.md": "Text is in .old/files/ on old/integration.\n",
    "docs/audits/files.md": "Text is in .old/files/ on old/integration.\n",
    "apps/pwa/desktop/src-tauri/tauri.conf.json": JSON.stringify({
      productName: "Old Name",
      identifier: "io.example.old.desktop",
      version: "1.0.0",
      app: { windows: [{ title: "Old Name", width: 900 }] },
    }),
  });
  r.commit("first");
  const read = (path) => readFileSync(join(r.dir, path), "utf8");
  return { r, read, run: () => r.run("bash", [SCRIPT]) };
}

test("a new display name and bundle prefix reach the Apple project and the desktop shell", { skip }, () => {
  const f = fixture({ bundleIdPrefix: "io.acme.app", displayName: "Acme" });
  const out = f.run();
  assert.equal(out.code, 0, out.out);
  assert.equal(
    out.stdout,
    "bundle prefix: io.acme.app, display name: Acme, state: .old on old/integration\n",
  );
  assert.equal(
    f.read("apps/apple/Project.swift"),
    PROJECT_SWIFT.replace("io.example.old", "io.acme.app").replace("Old Name", "Acme"),
  );
  assert.deepEqual(JSON.parse(f.read("apps/pwa/desktop/src-tauri/tauri.conf.json")), {
    productName: "Acme",
    identifier: "io.acme.app.desktop",
    version: "1.0.0",
    app: { windows: [{ title: "Acme", width: 900 }] },
  });
  assert.equal(f.read("broker/pkg/userservice/sh.go"), LABEL("io.acme.app.daemon"));
});

test("a new product name renames the state folder and the integration branch, in lower case", {
  skip,
}, () => {
  const f = fixture({ name: "Acme" });
  const out = f.run();
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /state: \.acme on acme\/integration\n$/);
  assert.equal(f.read("shared/common/stategit/stategit.go"), STATEGIT("acme"));
  assert.equal(
    f.read("worker/run.go"),
    'package runner\n\nconst brief = "commit under .acme/files/ for acme/integration; mail bold@old.example"\n',
  );
  assert.equal(f.read("docs/product/files.md"), "Text is in .acme/files/ on acme/integration.\n");
  assert.equal(f.read("docs/audits/files.md"), "Text is in .old/files/ on old/integration.\n");
});

test("without a product name it fails and leaves the tree as it was", {
  skip: hasJq ? false : "needs jq",
}, () => {
  const f = fixture({ name: null, goModule: "git.acme.dev/acme" });
  const out = f.run();
  assert.notEqual(out.code, 0);
  assert.equal(f.read("shared/go.mod"), "module example.com/app/shared\n\ngo 1.25\n");
  assert.equal(f.read("shared/common/stategit/stategit.go"), STATEGIT("old"));
});

test("a new Go module prefix is applied to every module path and import, and to nothing else", {
  skip,
}, () => {
  const f = fixture({ goModule: "git.acme.dev/acme" });
  const out = f.run();
  assert.equal(out.code, 0, out.out);
  assert.match(out.stdout, /^go module: example\.com\/app -> git\.acme\.dev\/acme \(run mise run gen\)\n/);
  assert.equal(f.read("shared/go.mod"), "module git.acme.dev/acme/shared\n\ngo 1.25\n");
  assert.equal(
    f.read("broker/go.mod"),
    "module git.acme.dev/acme/broker\n\nrequire git.acme.dev/acme/shared v0.0.0\n",
  );
  assert.equal(
    f.read("broker/main.go"),
    'package main\n\nimport "git.acme.dev/acme/shared/db"\n\nconst site = "https://example.com/apps"\n',
  );
  assert.equal(f.read("apps/pwa/node_modules/x/a.go"), 'import "example.com/app/shared/db"\n');
});

test("an unchanged product.json changes no file", { skip }, () => {
  const f = fixture({});
  const out = f.run();
  assert.equal(out.code, 0, out.out);
  assert.doesNotMatch(out.stdout, /go module:/);
  assert.equal(f.read("apps/apple/Project.swift"), PROJECT_SWIFT);
  assert.equal(f.read("shared/common/stategit/stategit.go"), STATEGIT("old"));
  assert.equal(f.read("broker/main.go").includes("example.com/app/shared/db"), true);
});

test("it works from a subfolder, on the repository root", { skip }, () => {
  const f = fixture({ displayName: "Acme" });
  const out = f.r.run("bash", [SCRIPT], { cwd: join(f.r.dir, "broker") });
  assert.equal(out.code, 0, out.out);
  assert.match(f.read("apps/apple/Project.swift"), /displayName\.getString\(default: "Acme"\)/);
});

test("without product.json it fails and leaves the tree as it was", {
  skip: hasJq ? false : "needs jq",
}, () => {
  const f = fixture({});
  f.r.remove("product.json");
  const out = f.run();
  assert.notEqual(out.code, 0);
  assert.equal(f.read("apps/apple/Project.swift"), PROJECT_SWIFT);
  assert.equal(f.read("shared/go.mod"), "module example.com/app/shared\n\ngo 1.25\n");
});
