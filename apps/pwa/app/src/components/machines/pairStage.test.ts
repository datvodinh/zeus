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

test("a minute with nothing from the computer shows the hint, and anything heard replaces it", () => {
  expect(pairStage(undefined, NO_CONTACT_MS - 1)).toBe("waiting");
  expect(pairStage(undefined, NO_CONTACT_MS)).toBe("nocontact");
  expect(pairStage(code("waiting"), NO_CONTACT_MS)).toBe("nocontact");
  expect(pairStage(code("joining"), NO_CONTACT_MS * 5)).toBe("joining");
});

test("a failure names the computer when the broker knows it", () => {
  expect(failureCopy("stopped", "Mini").title).toBe("Mini Stopped Waiting");
  expect(failureCopy("stopped", "").title).toBe("Your Computer Stopped Waiting");
  expect(failureCopy("denied", "Mini").done).toBe(true);
  expect(failureCopy("code_used", "Mini").title).toBe("This Code Was Already Used");
});
