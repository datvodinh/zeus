import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { byText, repo } from "../testkit/fixture.mjs";

const AUDIT = "docs/audits/2026-01-01-first.md";
const FINISHED = "docs/projects/finished/alpha/plan.md";

function landed() {
  const r = repo({
    [AUDIT]: "# Audit\n",
    "docs/audits/README.md": "# Audits\n",
    [FINISHED]: "# Plan\n",
    "docs/projects/finished/README.md": "# Finished\n",
    "docs/projects/beta/plan.md": "# Beta\n",
    "docs/product/overview.md": "# Overview\n",
  });
  r.tool("docs/frozen.mjs");
  r.commit("first");
  return r;
}

function check(r) {
  r.git("add", "-A");
  const out = r.run(process.execPath, [join(r.dir, "tools/docs/frozen.mjs")]);
  const refused = out.stderr
    .split("\n")
    .filter((l) => l.endsWith(": an audit or a finished project is never changed after it lands"))
    .map((l) => l.split(":")[0]);
  return { ...out, refused };
}

function allows(r) {
  const out = check(r);
  assert.equal(out.code, 0, out.out);
  assert.equal(out.out, "");
}

function refuses(r, ...paths) {
  const out = check(r);
  assert.equal(out.code, 1, out.out);
  assert.deepEqual(out.refused.toSorted(byText), paths.toSorted(byText));
  assert.match(
    out.stderr,
    /frozen: write a new dated audit that names the one it corrects, or move the project back out/,
  );
}

test("nothing staged passes in silence, and so does a first commit", () => {
  allows(landed());
  const fresh = repo({ [AUDIT]: "# Audit\n", [FINISHED]: "# Plan\n" });
  fresh.tool("docs/frozen.mjs");
  assert.equal(check(fresh).code, 0);
});

test("an edit to a landed audit or finished project is refused", () => {
  const r = landed();
  r.write({
    [AUDIT]: "# Audit, corrected\n",
    [FINISHED]: "# Plan, corrected\n",
    "docs/product/overview.md": "# New\n",
  });
  refuses(r, AUDIT, FINISHED);
});

test("deleting a landed audit or finished project is refused", () => {
  const r = landed();
  r.remove(AUDIT, "docs/projects/finished/alpha");
  refuses(r, AUDIT, FINISHED);
});

test("renaming an audit, or moving one out of audits, is refused", () => {
  const r = landed();
  r.git("mv", AUDIT, "docs/audits/2026-01-02-renamed.md");
  refuses(r, AUDIT);
  const moved = landed();
  moved.git("mv", AUDIT, "docs/product/first.md");
  refuses(moved, AUDIT);
});

test("a new audit and edits to the two indexes are allowed", () => {
  const r = landed();
  r.write({
    "docs/audits/2026-02-01-second.md": "# Second, corrects the first\n",
    "docs/audits/README.md": "# Audits\n\n- second\n",
    "docs/projects/finished/README.md": "# Finished\n\n- alpha\n",
  });
  allows(r);
});

test("a project moving into finished is allowed, with its last edit", () => {
  const r = landed();
  r.git("mv", "docs/projects/beta", "docs/projects/finished/beta");
  r.write({ "docs/projects/finished/beta/result.md": "# Result\n" });
  allows(r);
});

test("a new file in a project that already finished is refused", () => {
  const r = landed();
  r.write({ "docs/projects/finished/alpha/afterthought.md": "# More\n" });
  refuses(r, "docs/projects/finished/alpha/afterthought.md");
});

test("a finished project may move back out to be reopened, active or stale, and nowhere else", () => {
  const active = landed();
  active.git("mv", "docs/projects/finished/alpha", "docs/projects/alpha");
  allows(active);

  const stale = landed();
  stale.write({ "docs/projects/stale/keep.md": "x\n" });
  stale.commit();
  stale.git("mv", "docs/projects/finished/alpha", "docs/projects/stale/alpha");
  allows(stale);

  const elsewhere = landed();
  elsewhere.write({ "docs/product/keep.md": "x\n" });
  elsewhere.commit();
  elsewhere.git("mv", FINISHED, "docs/product/plan.md");
  refuses(elsewhere, FINISHED);
});

test("renaming a file inside a finished project is refused", () => {
  const r = landed();
  r.git("mv", FINISHED, "docs/projects/finished/alpha/renamed.md");
  refuses(r, FINISHED);
});
