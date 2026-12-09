import { expect, test } from "vitest";
import { approvalVm } from "../../test/vm.ts";
import {
  actionText,
  amountOf,
  consequence,
  factLines,
  loginName,
  monoActions,
  rulePattern,
  threadWord,
} from "./words.ts";

test.each([
  [{ action: "pair", detail: "Studio", machine: "m1" }, "Add Studio"],
  [{ action: "pair", detail: "", machine: "m1" }, "Add m1"],
  [
    { action: "peer_message", why: "Asks for the schema", detail: "line one\nline two" },
    "Asks for the schema",
  ],
  [{ action: "peer_message", why: "", detail: "line one\nline two" }, "line one"],
  [{ action: "peer_message", why: "", detail: "" }, ""],
  [{ action: "shell", detail: "rm -rf build" }, "rm -rf build"],
  [{ action: "network", detail: "" }, "network"],
])("actionText of %j is %j", (over, want) => {
  expect(actionText(approvalVm(over))).toBe(want);
});

test.each([
  [{ action: "peer_message", threadTitle: "Docs", why: "ignored" }, "To Docs"],
  [{ action: "schedule", why: "Every morning" }, "Every morning"],
  [{ action: "schedule", why: "" }, ""],
  [{ action: "capability", nodeName: "db", write: true, why: "ignored" }, "db · Write"],
  [{ action: "capability", nodeName: "db", write: false }, "db · Read"],
  [{ action: "capability", nodeName: "" }, "Uses a capability"],
  [{ action: "push", why: "Needs review" }, "Needs review"],
  [{ action: "push" }, "Publishes outside the machine"],
  [{ action: "file_write" }, "Writes a file"],
  [{ action: "file_read" }, "Reads outside the project"],
  [{ action: "network" }, "Reaches the network"],
  [{ action: "cu_action" }, "Acts on the screen"],
  [{ action: "pair" }, "Joins your machines"],
  [{ action: "secret" }, "Hands a credential to the agent"],
  [{ action: "shell" }, ""],
  [{ action: "something_new" }, ""],
])("consequence of %j is %j", (over, want) => {
  expect(consequence(approvalVm(over))).toBe(want);
});

test.each([
  ["Pay $1,250.50 to the vendor", "$1,250.50"],
  ["costs $40", "$40"],
  ["$5 then $9", "$5"],
  ["40 dollars", undefined],
  ["$ 40", undefined],
  ["", undefined],
])("the amount in %j is %j", (detail, want) => {
  expect(amountOf(approvalVm({ detail }))).toBe(want);
});

test.each([
  [{ action: "peer_message", fromTitle: "Api" }, "from Api"],
  [{ action: "schedule", threadTitle: "x" }, "New schedule"],
  [{ action: "shell", threadTitle: "Fix login" }, "Fix login"],
])("threadWord of %j is %j", (over, want) => {
  expect(threadWord(approvalVm(over))).toBe(want);
});

test.each([
  ["git push origin main", "git push origin*"],
  ["npm run build -- --watch", "npm run build*"],
  ["rm -rf build", "rm*"],
  ["cat /etc/hosts", "cat*"],
  ["FOO=1 make", "FOO=1*"],
  ["./run.sh now", "./run.sh*"],
  ["sleep 30", "sleep*"],
  ["  ls  ", "ls*"],
  ["a b c d e", "a b c*"],
  ["", "*"],
])("the rule pattern for %j is %j", (cmd, want) => {
  expect(rulePattern(cmd)).toBe(want);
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

test("commands are monospaced, a pairing and a message are not", () => {
  expect(monoActions.has("shell")).toBe(true);
  expect(monoActions.has("pair")).toBe(false);
  expect(monoActions.has("peer_message")).toBe(false);
});
