import { expect, test } from "vitest";
import { keyOf, kindName } from "./credentials.ts";

test("keyOf joins kind and name", () => {
  expect(keyOf({ kind: "env_var", name: "NPM_TOKEN" })).toBe("env_var:NPM_TOKEN");
  expect(keyOf({ kind: "github_token", name: "octo" })).toBe("github_token:octo");
});

test("kindName names every kind of credential the list shows", () => {
  expect(kindName).toEqual({
    connection: "Connection",
    github_token: "GitHub",
    env_var: "Environment variable",
    ssh_key: "SSH key",
    login: "Login",
    secret: "Secret",
  });
});
