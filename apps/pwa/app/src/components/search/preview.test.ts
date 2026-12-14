import { expect, test } from "vitest";
import { preview } from "./preview.ts";

test("a link becomes its title and Markdown marks go, as the broker's project rows", () => {
  expect(preview("**Done.** I'll re-run [Build on Windows](thread:th_1).\n\n- `dotnet` ok")).toBe(
    "Done. I'll re-run Build on Windows. dotnet ok",
  );
});

test("a long message ends with an ellipsis at 140 characters", () => {
  const t = preview("a ".repeat(200));
  expect(Array.from(t).length).toBe(140);
  expect(t.endsWith("…")).toBe(true);
});
