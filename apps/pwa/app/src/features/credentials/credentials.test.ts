import { expect, test } from "vitest";
import { keyOf, kindName } from "./credentials.ts";

test("keyOf joins kind and name", () => {
  expect(keyOf({ kind: "connection", name: "stripe" })).toBe("connection:stripe");
  expect(keyOf({ kind: "github_token", name: "octo" })).toBe("github_token:octo");
});

test("kindName names the two kinds left: a connection and a GitHub account", () => {
  expect(kindName).toEqual({
    connection: "Connection",
    github_token: "GitHub",
  });
});
