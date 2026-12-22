import { describe, expect, test } from "vitest";
import { findRepositories, linkedRepository, piecesOf, type Reachable } from "./search.ts";

const repo = (name: string, takenBy = "") => ({ name, private: true, takenBy });
const reach: Reachable = {
  app: true,
  repositories: [
    repo("acme/web-billing"),
    repo("acme/billing"),
    repo("acme/billing-api"),
    repo("acme/Docs"),
    repo("labs/docs"),
    repo("labs/billing-poc", "p9"),
  ],
  owners: ["acme", "labs"],
};
const find = (query: string, owner = "") =>
  findRepositories(reach, query, { owner, makeIn: "acme", has: (r) => r === "labs/docs" });
const names = (query: string, owner = "") => find(query, owner).free.map((r) => r.name);

describe("linkedRepository", () => {
  test.each([
    ["https://github.com/acme/web", "acme/web"],
    ["https://github.com/acme/web.git", "acme/web"],
    ["git@github.com:acme/web.git", "acme/web"],
    ["github.com/acme/my.site/pull/12?tab=files#x", "acme/my.site"],
    ["  https://github.com/acme/web/ ", "acme/web"],
    ["https://github.com/acme", ""],
    ["acme/web", ""],
  ])("%j is %j", (text, want) => expect(linkedRepository(text)).toBe(want));
});

describe("findRepositories", () => {
  test("with nothing typed: what your computers have, the rest, then what other projects have", () => {
    expect(find("").groups.map((g) => [g.head, g.items.length])).toEqual([
      ["On your computers", 1],
      ["Other repositories", 4],
      ["Used by another project", 1],
    ]);
  });

  test.each([
    [
      "the whole name first, then what starts with it",
      "billing",
      "",
      ["acme/billing", "acme/billing-api", "acme/web-billing"],
    ],
    ["every word, in any order", "api acme", "", ["acme/billing-api"]],
    ["capitals do not matter", "DOCS", "", ["acme/Docs", "labs/docs"]],
    ["one owner's", "docs", "labs", ["labs/docs"]],
    ["an address finds only its own", "https://github.com/acme/billing", "", ["acme/billing"]],
    ["an address of none it reaches", "https://github.com/acme/bill", "", []],
  ])("%s", (_, query, owner, want) => expect(names(query, owner)).toEqual(want));

  test("another project's shows and cannot be chosen", () => {
    expect(find("poc").groups).toEqual([{ head: "Used by another project", items: [reach.repositories[5]] }]);
    expect(names("poc")).toEqual([]);
  });

  test.each([
    ["the words, as a name", "Invoice Tool", "", { owner: "acme", name: "invoice-tool" }],
    ["the owner typed", "labs/new", "", { owner: "labs", name: "new" }],
    ["the owner chosen", "new", "labs", { owner: "labs", name: "new" }],
    ["one that exists there", "docs", "", undefined],
    ["an address", "https://github.com/acme/new", "", undefined],
  ])("offers to make: %s", (_, query, owner, want) => expect(find(query, owner).make).toEqual(want));

  test("offers none where the App may make none", () => {
    const found = findRepositories({ ...reach, owners: [] }, "new", {
      owner: "",
      makeIn: "",
      has: () => false,
    });
    expect(found.make).toBeUndefined();
  });
});

test("piecesOf marks what was found and keeps every letter", () => {
  expect(piecesOf("acme/Billing-web", "bill").map((p) => [p.text, p.found, p.owner])).toEqual([
    ["acme/", false, true],
    ["Bill", true, false],
    ["ing-web", false, false],
  ]);
});
