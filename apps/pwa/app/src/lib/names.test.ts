import { expect, test } from "vitest";
import { loginName, loginSite, planName, systemName } from "./names.ts";

test.each([
  ["darwin", "macOS"],
  ["macos", "macOS"],
  ["linux", "Linux"],
  ["windows", "Windows"],
  ["freebsd", "freebsd"],
  ["", ""],
])("systemName(%j) is %j", (os, want) => {
  expect(systemName(os)).toBe(want);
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

test("the ChatGPT sign-in of OpenCode is confirmed at ChatGPT", () => {
  expect(loginSite("opencode")).toBe("ChatGPT");
  expect(loginSite("grok-build")).toBe("Grok");
});

test.each([
  ["plus", "Plus"],
  ["free_workspace", "Free Workspace"],
  ["self_serve_business_usage_based", "Business"],
  ["", ""],
])("the plan %j is read as %j", (plan, want) => {
  expect(planName(plan)).toBe(want);
});
