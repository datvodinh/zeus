import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "affected/tools-key.sh");
const ROOT =
  '# Pins every tool.\n[settings]\nexperimental = true\n\n[tools]\ngo = "1.27.5"\nnode = "24.22.3"\n\n[tasks.check]\nrun = "go vet ./..."\n';
const APPLE = '[tools]\ntuist = { version = "4", os = ["macos"] }\n\n[tasks.open]\nrun = "tuist generate"\n';

function tree() {
  const r = repo({
    "mise.toml": ROOT,
    "apps/apple/mise.toml": APPLE,
    "broker/mise.toml": '[tasks.check]\nrun = "go test ./..."\n',
  });
  r.commit("tools");
  return r;
}
function key(r) {
  const out = r.run("bash", [SCRIPT]);
  assert.equal(out.code, 0, out.stderr);
  assert.match(out.stdout, /^[0-9a-f]{40}\n$/);
  return out.stdout;
}

test("a task, a comment or a new task file leaves the key as it was", () => {
  const r = tree();
  const before = key(r);
  r.write({
    "mise.toml": ROOT.replace("go vet ./...", "go vet -tags integration ./...").replace(
      "# Pins every tool.",
      "# Every tool.",
    ),
    "broker/mise.toml":
      '[tasks.check]\nrun = "go test -race ./..."\n\n[tasks.build]\ntools = { ko = "0.19.1" }\nrun = "ko build"\n',
    "apps/apple/mise.toml": APPLE.replace("[tools]\n", "[tools]\n# Tuist makes the project.\n\n").replace(
      "tuist generate",
      "tuist generate --no-open",
    ),
    "proto/mise.toml": '[tasks.gen]\nrun = "buf generate"\n',
  });
  r.commit("tasks");
  assert.equal(key(r), before);
});

test("a tool's version, a new tool in any folder, a tool's own table or a setting changes the key", () => {
  const r = tree();
  const seen = new Set([key(r)]);
  const changes = [
    { "mise.toml": ROOT.replace("1.27.5", "1.27.6") },
    { "apps/apple/mise.toml": APPLE.replace("[tasks.open]", 'swiftlint = "0.65.1"\n\n[tasks.open]') },
    { "proto/mise.toml": '[tools]\nbuf = "1.75.0"\n' },
    { "mise.toml": `${ROOT}\n[tools.rust]\nversion = "1.100.0"\n` },
    { "mise.toml": ROOT.replace("experimental = true", "experimental = false") },
  ];
  for (const change of changes) {
    r.write(change);
    r.commit("tools");
    const k = key(r);
    assert.ok(!seen.has(k), JSON.stringify(change));
    seen.add(k);
  }
});

test("a checkout with Windows line ends has the key of one without", () => {
  const r = tree();
  const before = key(r);
  r.write({
    "mise.toml": ROOT.replaceAll("\n", "\r\n"),
    "apps/apple/mise.toml": APPLE.replaceAll("\n", "\r\n"),
  });
  assert.equal(key(r), before);
});
