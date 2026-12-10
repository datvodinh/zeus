import { expect, test } from "vitest";
import { fileSub, folder, rawURL, readOnly, size, thumbURL, trail, when, who } from "./words.ts";

test("who wrote it: You, the thread's title, or the Coordinator", () => {
  expect(who({ kind: "human" } as never)).toBe("You");
  expect(who({ kind: "thread", threadTitle: "Fix totals" } as never)).toBe("Fix totals");
  expect(who({ kind: "thread", threadTitle: "" } as never)).toBe("A thread");
  expect(who(undefined)).toBe("Coordinator");
});

test("when: the time today, Yesterday, else the month and day", () => {
  const now = new Date(2026, 11, 11, 15, 0).getTime();
  expect(when(new Date(2026, 11, 11, 9, 6).getTime(), now)).toBe("09:06");
  expect(when(new Date(2026, 11, 10, 23, 0).getTime(), now)).toBe("Yesterday");
  expect(when(new Date(2026, 10, 24).getTime(), now)).toBe("Nov 24");
  expect(when(0, now)).toBe("");
});

test("sizes in B, KB and MB", () => {
  expect(size(12)).toBe("12 B");
  expect(size(2048)).toBe("2 KB");
  expect(size(1.5 * 1024 * 1024)).toBe("1.5 MB");
  expect(size(12 * 1024 * 1024)).toBe("12 MB");
});

test("folders and trails as the apps name them", () => {
  expect(folder("outputs")).toBe("Outputs");
  expect(folder(".trash")).toBe("Recently Deleted");
  expect(folder("invoices/2026")).toBe("2026");
  expect(trail("memory/knowledge.md")).toBe("Memory");
  expect(trail("notes/drafts/a.md")).toBe("notes › Drafts");
  expect(trail("uploads/2026-12-11/shot.png")).toBe("Uploads");
  expect(trail("README.md")).toBe("Root");
});

test("the line under a name, and a conflict copy's", () => {
  const e = { by: { kind: "human" }, modifiedMs: 0n, size: 2048n, conflictOf: "" };
  expect(fileSub(e as never)).toBe("You · 2 KB");
  expect(fileSub({ ...e, conflictOf: "a.md" } as never)).toBe("Conflict copy · You");
});

test("links to the bytes and the thumbnail, and what is read only", () => {
  expect(rawURL("p1", "a b/c.md", 2)).toBe("/v1/files/p1/raw?path=a+b%2Fc.md&v=2");
  expect(thumbURL("p1", "s.png")).toBe("/v1/files/p1/thumb?path=s.png");
  expect(readOnly({ path: "memory/rules.md" })).toBe(true);
  expect(readOnly({ path: "README.md" })).toBe(true);
  expect(readOnly({ path: "notes/a.md" })).toBe(false);
});
