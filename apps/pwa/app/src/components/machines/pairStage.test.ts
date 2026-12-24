import { expect, test } from "vitest";
import { failureCopy, NO_CONTACT_MS, pairStage } from "./pairStage.ts";

const code = (state: string, failure = "") => ({
  id: "sc1",
  state,
  failure,
  expiresMs: 0,
  machine: "m1",
  machineName: "Mini",
  os: "linux",
  arch: "amd64",
});

test.each([
  ["joining", "", "joining"],
  ["awaiting_approval", "", "approve"],
  ["approved", "", "approved"],
  ["online", "", "online"],
  ["failed", "denied", "failed"],
  ["failed", "code_expired", "waiting"],
  ["waiting", "", "waiting"],
])("%s/%s is the %s stage", (state, failure, want) => {
  expect(pairStage(code(state, failure), 0)).toBe(want);
});

test("a minute with nothing from the machine offers what to check", () => {
  expect(pairStage(undefined, NO_CONTACT_MS - 1)).toBe("waiting");
  expect(pairStage(code("waiting"), NO_CONTACT_MS)).toBe("nocontact");
});

test("a failure names the machine when the broker knows it", () => {
  expect(failureCopy("stopped", "Mini").title).toBe("Mini stopped waiting");
  expect(failureCopy("stopped", "").title).toBe("Your machine stopped waiting");
  expect(failureCopy("code_used", "Mini").title).toBe("This code was already used");
});
