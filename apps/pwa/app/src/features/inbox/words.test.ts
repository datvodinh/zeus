import { expect, test } from "vitest";
import { approvalVm, loginVm } from "../../test/vm.ts";
import { factLines, loginName, loginWords, stepWords } from "./words.ts";

const words = (over: Parameters<typeof approvalVm>[0]) => stepWords(approvalVm(over));

test("a new machine asks for its code, an old daemon without one only by its name", () => {
  const pair = { action: "pair", detail: "Mac mini (darwin arm64)", fingerprint: "7F2A 91C4" };
  expect(words(pair)).toEqual({
    q: "Does Mac mini show this code?",
    code: "7F2A 91C4",
    yes: "Yes, Add It",
    no: "No",
    done: ["Mac mini joined", "Not added"],
  });
  expect(words({ ...pair, fingerprint: "" }).q).toBe("Add Mac mini?");
  expect(words({ ...pair, detail: "" }).q).toBe("Does this machine show this code?");
});

test("a message between threads names both and shows what it says", () => {
  const w = words({ action: "peer_message", fromTitle: "Api", threadTitle: "Docs", detail: "Which schema?" });
  expect([w.q, w.told]).toEqual(["Let Api write to Docs?", "Which schema?"]);
});

test("a schedule is asked by its name, with what it runs under it", () => {
  const w = words({ action: "schedule", detail: 'Schedule "Nightly tests", daily 3:00: pnpm test' });
  expect([w.q, w.cmd]).toEqual(["Let Nightly tests run on its own?", "daily 3:00: pnpm test"]);
  expect(words({ action: "schedule", detail: "pnpm test" })).toMatchObject({
    q: "Let this schedule run?",
    cmd: "pnpm test",
  });
});

test("a change made outside the app is kept or put back", () => {
  const w = words({ action: "repository_change", detail: "+ port 9000" });
  expect([w.yes, w.no, w.done]).toEqual(["Keep It", "Put It Back", ["Kept", "Put back"]]);
});

test.each([
  [{ action: "shell", why: "Don't run this twice", detail: "rm -rf build" }, "Don’t run this twice"],
  [{ action: "push", why: "", detail: "main" }, "Publish outside the machine?"],
  [{ action: "something_new", why: "", detail: "x" }, "Allow this step?"],
])("the step %j asks %s", (over, want) => {
  expect(words(over).q).toBe(want);
});

test("a step shows what it runs, but never the same words twice", () => {
  expect(words({ why: "Clean the build", detail: "rm -rf build" }).cmd).toBe("rm -rf build");
  expect(words({ why: "Clean the build", detail: "Clean the build" }).cmd).toBeUndefined();
});

test("a sign-in names the machine it is on, or the coordinator", () => {
  expect(loginWords(loginVm({ harness: "codex", machineName: "Studio" }))).toBe(
    "Sign in to ChatGPT on Studio",
  );
  expect(loginWords(loginVm({ harness: "codex", machine: "coordinator" }))).toBe(
    "Sign in to ChatGPT for the coordinator",
  );
});

test.each([
  ["codex", "ChatGPT"],
  ["opencode", "ChatGPT in OpenCode"],
  ["claude-code", "Claude"],
  ["gemini-cli", "Google"],
  ["grok-build", "Grok"],
  ["computer-use", "Computer Use"],
  ["mystery", "mystery"],
])("signing in to %s is named %s", (h, want) => {
  expect(loginName(h)).toBe(want);
});

test("a fact splits at its first space; a fact without one has no value", () => {
  expect(factLines(["branch main", "to origin and upstream", "force", ""])).toEqual([
    { k: "branch", v: "main" },
    { k: "to", v: "origin and upstream" },
    { k: "force", v: "" },
    { k: "", v: "" },
  ]);
});
