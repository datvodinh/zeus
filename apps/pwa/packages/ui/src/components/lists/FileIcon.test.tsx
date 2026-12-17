import { expect, test } from "vitest";
import { fileGlyph } from "./FileIcon.tsx";

test("a name picks code, a picture or a page", () => {
  expect(fileGlyph("refunds.csv")).toBe("code");
  expect(fileGlyph("main.GO")).toBe("code");
  expect(fileGlyph("shot.png")).toBe("image");
  expect(fileGlyph("plan.md")).toBe("doc");
  expect(fileGlyph("Makefile")).toBe("doc");
  expect(fileGlyph(".env")).toBe("doc");
});
