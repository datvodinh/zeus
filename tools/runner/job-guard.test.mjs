import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { TOOLS, tempDir } from "../testkit/fixture.mjs";

const SCRIPT = join(TOOLS, "runner/job-guard.sh");
const REPO = "owner/zeus";

function guard(event, payload) {
  const env = { PATH: process.env.PATH, GITHUB_REPOSITORY: REPO, GITHUB_EVENT_NAME: event };
  if (payload !== undefined) {
    const path = join(tempDir(), "event.json");
    writeFileSync(path, typeof payload === "string" ? payload : JSON.stringify(payload));
    env.GITHUB_EVENT_PATH = path;
  }
  const r = spawnSync("bash", [SCRIPT], { env, encoding: "utf8" });
  return { code: r.status, out: r.stdout + r.stderr };
}

const pr = (head) => ({ pull_request: { head: { repo: head === null ? null : { full_name: head } } } });

test("the repository's own pushes, dispatches and schedules run", () => {
  for (const event of ["push", "workflow_dispatch", "schedule", "merge_group", "release"]) {
    assert.equal(guard(event, {}).code, 0, event);
  }
});

test("a pull request from a branch of this repository runs", () => {
  assert.equal(guard("pull_request", pr(REPO)).code, 0);
  assert.equal(guard("pull_request_target", pr(REPO)).code, 0);
});

test("a pull request from a fork is refused, whatever the event", () => {
  for (const event of [
    "pull_request",
    "pull_request_target",
    "pull_request_review",
    "pull_request_review_comment",
  ]) {
    const r = guard(event, pr("stranger/zeus"));
    assert.equal(r.code, 1, event);
    assert.match(r.out, /::error::.*a pull request from stranger\/zeus/);
  }
});

test("a pull request whose fork was deleted is refused", () => {
  const r = guard("pull_request", pr(null));
  assert.equal(r.code, 1);
  assert.match(r.out, /unknown or deleted repository/);
});

test("a pull request without a readable payload is refused", () => {
  assert.equal(guard("pull_request").code, 1);
  assert.equal(guard("pull_request", "{not json").code, 1);
});

test("any other event is refused", () => {
  for (const event of ["issue_comment", "issues", "fork", "workflow_run", "discussion", ""]) {
    assert.equal(guard(event, {}).code, 1, event || "empty");
  }
});
