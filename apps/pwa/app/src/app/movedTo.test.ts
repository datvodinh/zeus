import { expect, test } from "vitest";
import { movedTo } from "./movedTo.ts";

test.each([
  ["/workers", "/machines"],
  ["/workers/m1", "/machines/m1"],
  ["/workers/m1/editor", "/machines/m1/editor"],
  ["/connections", "/machines/connections"],
  ["/connections/NPM_TOKEN", "/machines/connections/NPM_TOKEN"],
  ["/credentials", "/machines/connections"],
  ["/credentials/k", "/machines/connections/k"],
  ["/credentials/connection:stripe", "/machines/connections/stripe"],
  ["/machines/credentials", "/machines/connections"],
  ["/machines/credentials/connection%3Astripe", "/machines/connections/stripe"],
  ["/settings/agents", "/machines/agents"],
  ["/settings/agents/a1", "/machines/agents/a1"],
  ["/p/p1/coordinator", "/p/p1/settings/machines"],
  ["/p/p1/outputs", "/p/p1/files"],
  ["/p/p1/library", "/p/p1/files"],
  ["/p/p1/artifacts", "/p/p1/files"],
])("the old address %s is now %s", (old, now) => {
  expect(movedTo(old)).toBe(now);
});

test.each([
  "/",
  "/machines",
  "/workersx",
  "/connectionsx",
  "/settings",
  "/settings/agentsx",
  "/p/workers",
  "/p/p1/artifacts/q4-plan",
])("%s has not moved", (path) => {
  expect(movedTo(path)).toBeUndefined();
});
