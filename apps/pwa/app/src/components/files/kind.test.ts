import { expect, test } from "vitest";
import { iconOf } from "./kind.ts";

test.each([
  ["plan.md", "", "docText"],
  ["notes.txt", "", "docText"],
  ["LICENSE", "text/plain", "docText"],
  ["orders.ts", "", "code"],
  ["data.json", "application/json", "code"],
  ["refunds.csv", "text/csv", "table"],
  ["report.pdf", "", "pdf"],
  ["shot.PNG", "", "image"],
  ["photo", "image/heic", "image"],
  ["build.zip", "", "doc"],
])("%s of the type %j carries the icon %s", (name, mime, icon) => {
  expect(iconOf(name, mime)).toBe(icon);
});
