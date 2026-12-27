import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { repo, TOOLS } from "../testkit/fixture.mjs";

const again = (command) => {
  const r = repo();
  const out = r.run(join(TOOLS, "release/again.sh"), ["sh", "-c", `echo x >> tries; ${command}`], {
    env: { AGAIN_WAIT: "0" },
  });
  return { ...out, tries: readFileSync(join(r.dir, "tries"), "utf8").length / 2 };
};

test("a command that fails twice passes on its third try", () => {
  const out = again('[ "$(wc -l < tries)" -eq 3 ]');
  assert.deepEqual([out.code, out.tries], [0, 3]);
});

test("one that passes runs once, and one that keeps failing ends with its own code", () => {
  assert.deepEqual([again("true").tries, again("exit 7").code, again("exit 7").tries], [1, 7, 3]);
});
