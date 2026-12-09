import { expect, test } from "vitest";
import { harnessList, providerOf } from "./agents/agents.ts";
import { envModes, quiet, quietLabel } from "./options.ts";

test.each([
  ["", "Off"],
  ["21:00-07:00", "9 PM – 7 AM"],
  ["22:00-07:00", "10 PM – 7 AM"],
  ["23:00-08:00", "11 PM – 8 AM"],
  ["00:00-12:00", "12 AM – 12 PM"],
])("quiet hours %j read %s", (value, want) => {
  expect(quietLabel(value)).toBe(want);
});

test("every offered quiet-hours choice has its own label, and Off is first", () => {
  expect(quiet[0]).toBe("");
  expect(new Set(quiet.map(quietLabel)).size).toBe(quiet.length);
});

test("the environment modes are the three the broker knows, the default first", () => {
  expect(envModes.map((m) => m.value)).toEqual(["auto", "ask_installs", "ask_every"]);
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

test("every agent that can be added has a provider", () => {
  expect(harnessList.every((h) => providerOf(h) !== "")).toBe(true);
});
