import { expect, test } from "vitest";
import { asksNow, pageOf, type SignInNow, type SignInStep, stepOf } from "./step.ts";

const now = (over: Partial<SignInNow> = {}): SignInNow => ({ starts: true, signed: false, ...over });

test.each<[string, SignInNow, SignInStep, boolean]>([
  ["a machine that cannot start one shows its command", now({ starts: false }), "command", false],
  ["it asks until a code is there", now(), "asking", true],
  ["a code is shown", now({ code: "4F7K-2Q9D" }), "code", false],
  ["a code that ended stays while the next is asked for", now({ shown: "4F7K-2Q9D" }), "code", true],
  ["a refusal stops the asking", now({ shown: "4F7K-2Q9D", refused: "Studio is offline" }), "command", false],
  ["signed in wins", now({ signed: true, code: "4F7K-2Q9D", refused: "late" }), "done", false],
])("%s", (_, at, step, asks) => {
  expect(stepOf(at)).toBe(step);
  expect(asksNow(at)).toBe(asks);
});

test.each([
  ["https://auth.openai.com/codex/device", "auth.openai.com/codex/device"],
  ["https://accounts.x.ai/device?user_code=AB", "accounts.x.ai/device"],
  ["https://x.ai/", "x.ai"],
  ["", ""],
])("the page %j is read as %j", (url, want) => {
  expect(pageOf(url)).toBe(want);
});
