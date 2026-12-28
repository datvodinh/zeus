import type { FileBy, FileEntry } from "@app/protocol";
import { expect, test } from "vitest";
import { folder, madeBy, rawURL, readOnly, size, thumbURL, trail, who } from "./words.ts";

test("who wrote it: You, the thread's title, or the project's name", () => {
  expect(who({ kind: "human" } as FileBy, "Site")).toBe("You");
  expect(who({ kind: "thread", threadTitle: "Fix totals" } as FileBy, "Site")).toBe("Fix totals");
  expect(who({ kind: "thread", threadTitle: "" } as FileBy, "Site")).toBe("A thread");
  expect(who(undefined, "Site")).toBe("Site");
});

test("sizes in B, KB and MB", () => {
  expect(size(12)).toBe("12 B");
  expect(size(2048)).toBe("2 KB");
  expect(size(1.5 * 1024 * 1024)).toBe("1.5 MB");
  expect(size(12 * 1024 * 1024)).toBe("12 MB");
});

test("folders and trails as the apps name them", () => {
  expect(folder("outputs")).toBe("From agents");
  expect(folder(".trash")).toBe("Recently Deleted");
  expect(folder("invoices/2026")).toBe("2026");
  expect(trail("memory/knowledge.md")).toBe("Memory");
  expect(trail("notes/drafts/a.md")).toBe("drafts");
  expect(trail("uploads/2026-12-11/shot.png")).toBe("From you");
  expect(trail("README.md")).toBe("Files");
});

test("a file is by who wrote it, and a second version says so", () => {
  const e = { by: { kind: "human" }, conflictOf: "" } as FileEntry;
  expect(madeBy(e, "Site")).toBe("You");
  expect(madeBy({ ...e, conflictOf: "a.md" }, "Site")).toBe("Second version, You");
});

test("links to the bytes and the thumbnail, and what is read only", () => {
  expect(rawURL("p1", "a b/c.md", 2)).toBe("/v1/files/p1/raw?path=a+b%2Fc.md&v=2");
  expect(thumbURL("p1", "s.png")).toBe("/v1/files/p1/thumb?path=s.png");
  expect(readOnly({ path: "memory/rules.md" })).toBe(true);
  expect(readOnly({ path: "README.md" })).toBe(true);
  expect(readOnly({ path: "notes/a.md" })).toBe(false);
});
