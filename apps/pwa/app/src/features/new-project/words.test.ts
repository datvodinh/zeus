import { RequestError } from "@app/client";
import { expect, test } from "vitest";
import { machineVm } from "../../test/vm.ts";
import { createFailed, hostsOf } from "./words.ts";

const repo = "acme/site";

test.each([
  ["repository_taken", "acme/site belongs to another project"],
  ["repository_exists", "acme/site already exists. Pick it under Code, or use another name."],
  ["repository_unreachable", "The GitHub App can’t push to acme/site"],
  ["no_github_app", "This broker has no GitHub App"],
  ["internal", "Couldn’t start the project"],
])("a refusal with the code %s is said by its code, whatever its message says", (code, want) => {
  expect(createFailed(new RequestError(code, "repository_taken: no"), repo)).toBe(want);
});

test("a machine that is away says so itself, and any other error stays plain", () => {
  expect(createFailed(new RequestError("unavailable", "Mini is offline", "away"), repo)).toBe(
    "Mini is offline",
  );
  expect(createFailed(new Error("socket hang up"), repo)).toBe("Couldn’t start the project");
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
