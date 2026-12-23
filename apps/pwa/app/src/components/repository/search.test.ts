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
const here = (r: string) => r === "labs/docs";
const find = (query: string, called?: string) => findRepositories(reach, query, here, called);
const names = (query: string) => find(query).free.map((r) => r.name);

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
  test("with nothing typed: what your machines have, the rest, then what other projects have", () => {
    expect(find("").groups.map((g) => [g.head, g.items.length])).toEqual([
      ["On your machines", 1],
      ["Others", 4],
      ["Used by another project", 1],
    ]);
  });

  test("with none on a machine there is one list of yours", () => {
    const all = findRepositories(reach, "", () => false).groups;
    expect(all.map((g) => g.head)).toEqual(["Your repositories", "Used by another project"]);
  });

  test.each([
    [
      "the whole name first, then what starts with it",
      "billing",
      ["acme/billing", "acme/billing-api", "acme/web-billing"],
    ],
    ["every word, in any order", "api acme", ["acme/billing-api"]],
    ["capitals do not matter", "DOCS", ["acme/Docs", "labs/docs"]],
    ["an address finds only its own", "https://github.com/acme/billing", ["acme/billing"]],
    ["an address of none it reaches", "https://github.com/acme/bill", []],
  ])("%s", (_, query, want) => expect(names(query)).toEqual(want));

  test("another project's shows and cannot be chosen", () => {
    expect(find("poc").groups).toEqual([{ head: "Used by another project", items: [reach.repositories[5]] }]);
    expect(names("poc")).toEqual([]);
  });

  const site = { name: "site" };
  test.each([
    [
      "the project's name, for every owner",
      "",
      [
        { owner: "acme", ...site },
        { owner: "labs", ...site },
      ],
    ],
    [
      "the words, as a name",
      "Invoice Tool",
      ["acme", "labs"].map((owner) => ({ owner, name: "invoice-tool" })),
    ],
    ["only the owner typed", "labs/new", [{ owner: "labs", name: "new" }]],
    ["none that exists there", "docs", []],
    ["none for an address", "https://github.com/acme/new", []],
  ])("offers to make: %s", (_, query, want) => expect(find(query, "site").make).toEqual(want));

  test("offers none where only a choice is asked for", () => {
    expect(find("new").make).toEqual([]);
  });
});

test("piecesOf marks what was found and keeps every letter", () => {
  expect(piecesOf("acme/Billing-web", "bill").map((p) => [p.text, p.found, p.owner])).toEqual([
    ["acme/", false, true],
    ["Bill", true, false],
    ["ing-web", false, false],
  ]);
});
