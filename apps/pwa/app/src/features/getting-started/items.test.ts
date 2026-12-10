import { describe, expect, test } from "vitest";
import { itemsOf, shown } from "./items.ts";

const none = { passkeys: 0, computers: 0, app: false, projects: 0 };

describe("itemsOf", () => {
  test("a new owner has claimed the broker and nothing else, in onboarding's order", () => {
    const items = itemsOf(none);
    expect(items.map((i) => i.label)).toEqual([
      "Claim the broker",
      "Add a passkey",
      "Pair a computer",
      "Add the GitHub App",
      "Create a project",
    ]);
    expect(items.filter((i) => i.done).map((i) => i.key)).toEqual(["claim"]);
  });

  test("each item is done by its own fact", () => {
    expect(itemsOf({ ...none, passkeys: 1 }).find((i) => i.key === "passkey")?.done).toBe(true);
    expect(itemsOf({ ...none, computers: 1 }).find((i) => i.key === "computer")?.done).toBe(true);
    expect(itemsOf({ ...none, app: true }).find((i) => i.key === "github")?.done).toBe(true);
    expect(itemsOf({ ...none, projects: 2 }).find((i) => i.key === "project")?.done).toBe(true);
  });

  test("Create a project waits on a computer and the GitHub App", () => {
    expect(itemsOf(none).find((i) => i.key === "project")?.waits).toBe(true);
    expect(itemsOf({ ...none, computers: 1 }).find((i) => i.key === "project")?.waits).toBe(true);
    expect(itemsOf({ ...none, computers: 1, app: true }).find((i) => i.key === "project")?.waits).toBe(false);
  });
});

describe("shown", () => {
  test("shows until dismissed, or until it was seen with every item done", () => {
    expect(shown({ kept: "", loaded: true })).toBe(true);
    expect(shown({ kept: "done", loaded: true })).toBe(false);
    expect(shown({ kept: "dismissed", loaded: true })).toBe(false);
  });

  test("nothing shows before what it counts has loaded", () => {
    expect(shown({ kept: "", loaded: false })).toBe(false);
  });
});
