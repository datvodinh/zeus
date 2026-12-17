import { expect, test } from "vitest";
import { providerOf } from "./agents/agents.ts";
import { quietLabel } from "./options.ts";

test.each([
  ["", "Off"],
  ["21:00-07:00", "9 PM – 7 AM"],
  ["22:00-07:00", "10 PM – 7 AM"],
  ["23:00-08:00", "11 PM – 8 AM"],
  ["00:00-12:00", "12 AM – 12 PM"],
])("quiet hours %j read %s", (value, want) => {
  expect(quietLabel(value)).toBe(want);
});

test.each([
  ["claude-code", "", "anthropic"],
  ["computer-use", "", "anthropic"],
  ["codex", "", "openai"],
  ["gemini-cli", "", "google"],
  ["grok-build", "", "xai"],
  ["opencode", "mistral/large", "mistral"],
  ["opencode", "", "openrouter"],
  ["unknown", "some-model", "openrouter"],
  ["opencode", "/odd", ""],
])("the provider of %s with model %j is %s", (harness, model, want) => {
  expect(providerOf(harness, model)).toBe(want);
});
