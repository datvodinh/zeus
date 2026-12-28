import { expect, test } from "vitest";
import { iconOf, wordOf } from "./kind.ts";

test.each([
  ["plan.md", "", "doc", "Document"],
  ["notes.txt", "", "doc", "Text"],
  ["server.log", "", "doc", "Log"],
  ["LICENSE", "text/plain", "doc", "Text"],
  ["orders.ts", "", "code", "TypeScript"],
  ["twice.py", "text/x-python", "code", "Python"],
  ["data.json", "application/json", "code", "JSON"],
  ["build.gradle", "text/plain", "code", "Text"],
  ["refunds.csv", "text/csv", "table", "Table"],
  ["report.pdf", "", "pdf", "PDF"],
  ["shot.PNG", "", "photo", "Picture"],
  ["photo", "image/heic", "photo", "Picture"],
  ["build.zip", "", "zip", "Archive"],
  ["logs.tar.gz", "application/gzip", "zip", "Archive"],
  ["contract.docx", "application/zip", "file", "File"],
  ["Makefile.constructor", "", "file", "File"],
])("%s of the type %j carries the icon %s and is called %s", (name, mime, icon, word) => {
  expect([iconOf(name, mime), wordOf(name, mime)]).toEqual([icon, word]);
});
