import { expect, test } from "vitest";
import { repoLine, repoName, repoTitle } from "./repos.ts";

test.each([
  ["acme/billing-web", [], "billing-web"],
  ["acme/billing-web", ["acme/billing-web", "acme/api"], "billing-web"],
  ["acme/site", ["acme/site", "other/site"], "acme/site"],
  ["site", [], "site"],
  ["", [], ""],
])("repoName(%j) among %j is %j", (repo, all, want) => {
  expect(repoName(repo, all)).toBe(want);
});

test.each([
  ["acme/pricing-study", "Pricing study"],
  ["acme/snake_case__name", "Snake case name"],
  ["solo", "Solo"],
  ["acme/-", ""],
  ["", ""],
])("repoTitle(%j) is %j", (repo, want) => {
  expect(repoTitle(repo)).toBe(want);
});

test("repoLine joins short names and keeps the owner only where two repositories share a name", () => {
  expect(repoLine(["acme/site", "other/site", "acme/api"])).toBe("acme/site, other/site, api");
  expect(repoLine([])).toBe("");
});
