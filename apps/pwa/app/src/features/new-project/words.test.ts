import { RequestError } from "@app/client";
import { expect, test } from "vitest";
import { machineVm } from "../../test/vm.ts";
import { createFailed, hostsOf } from "./words.ts";

const repo = "acme/site";

test.each([
  ["repository_taken", "acme/site belongs to another project"],
  ["repository_exists", "acme/site already exists. Pick it under Code, or use another name."],
  ["no_github_app", "This broker has no GitHub App"],
])("a refusal with the code %s is said by its code, whatever its message says", (code, want) => {
  expect(createFailed(new RequestError(code, "repository_taken: no"), repo)).toBe(want);
});

test("a machine that is away says so itself, and any other error says why", () => {
  expect(createFailed(new RequestError("unavailable", "Mini is offline", "away"), repo)).toBe(
    "Mini is offline",
  );
  expect(createFailed(new Error("socket hang up"), repo)).toBe("Couldn’t start the project: socket hang up");
});

test.each([
  ["bad_request", "unknown project look cap.x"],
  ["internal", "connection refused"],
  ["repository_unreachable", "the GitHub App cannot push to acme/site (403)"],
])("a refusal the app has no words of its own for (%s) says the broker's", (code, message) => {
  expect(createFailed(new RequestError(code, message), repo)).toBe(`Couldn’t start the project: ${message}`);
});

test("the first machine that is on runs a project, else the first that can", () => {
  const off = machineVm({ id: "m1", online: false });
  const waiting = machineVm({ id: "m2", status: "pending" });
  const plain = machineVm({ id: "m3", canHost: false });
  const on = machineVm({ id: "m4" });
  expect(hostsOf([off, waiting, plain, on])).toEqual({ hosts: [off, on], first: "m4" });
  expect(hostsOf([off, plain]).first).toBe("m1");
  expect(hostsOf([plain]).first).toBe("");
});
