import { expect, test } from "vitest";
import { repoName, repoTitle, slugOf } from "./repos.ts";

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

test.each([
  ["Billing web", "billing-web"],
  ["  Pricing   Study!  ", "pricing-study"],
  ["v1.2_final-cut", "v1.2_final-cut"],
  ["Café Ünïcode", "caf-n-code"],
  ["日本語", ""],
  ["", ""],
  ["---", ""],
  ["a/b\\c", "a-b-c"],
])("slugOf(%j) is %j", (name, want) => {
  expect(slugOf(name)).toBe(want);
});
