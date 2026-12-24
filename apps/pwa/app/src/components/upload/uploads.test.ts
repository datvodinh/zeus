import { beforeEach, expect, test, vi } from "vitest";
import { textFile as file, manual } from "../../test/transport.ts";
import { refs } from "./send.ts";
import { Uploads } from "./uploads.ts";

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:preview");
  URL.revokeObjectURL = vi.fn();
});

test("a project file goes in once, ready, by its path", () => {
  const u = new Uploads(manual().t);
  u.reference("p1", "outputs/plan.md", 10, "text/markdown");
  u.reference("p1", "outputs/plan.md", 10, "text/markdown");
  expect(u.tray("p1")).toHaveLength(1);
  expect(
    refs(
      u,
      u.tray("p1").map((x) => x.id),
    ),
  ).toEqual([{ ref: { case: "path", value: "outputs/plan.md" } }]);
});

test("Add File puts a file straight in, and a refusal throws the broker's words", async () => {
  const { t, calls } = manual();
  const u = new Uploads(t);
  const done = u.put("p1", file("plan.md", "text/markdown"));
  calls[0]?.ok({ path: "uploads/d/plan.md" });
  expect((await done).path).toBe("uploads/d/plan.md");
  const bad = u.put("p1", file("x.md"));
  calls[1]?.fail("no such project");
  await expect(bad).rejects.toThrow("no such project");
  expect(u.tray("p1")).toEqual([]);
});
