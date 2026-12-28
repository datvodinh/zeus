import { expect, test } from "vitest";
import { readAs } from "./raw.ts";

const t = new TextEncoder();

test.each([
  ["a.md", "", t.encode("# A"), "doc"],
  ["a.csv", "text/csv", t.encode("a,b"), "table"],
  ["a.pdf", "application/pdf", t.encode("%PDF"), "pdf"],
  ["a.bin", "image/png", t.encode("x"), "picture"],
  ["a.go", "", t.encode("package a"), "text"],
  ["a.txt", "text/plain", new Uint8Array([0xff, 0xfe, 0xfd]), "other"],
  ["a.log", "text/plain", new Uint8Array(2 << 20), "other"],
  ["a.zip", "application/zip", t.encode("PK"), "archive"],
])("%s sent as %j reads as its kind", (name, mime, bytes, kind) => {
  const read = readAs(name, mime, bytes);
  expect(read.kind).toBe(kind);
  expect(read.text).toBe(["doc", "table", "text"].includes(kind) ? new TextDecoder().decode(bytes) : "");
});
