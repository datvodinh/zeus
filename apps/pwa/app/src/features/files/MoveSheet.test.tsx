import type { FileEntry } from "@app/protocol";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { folders, MoveSheet } from "./MoveSheet.tsx";

const f = (path: string) => ({ path }) as FileEntry;

test("the folders are every one that holds a file, outside Recently Deleted and Memory, A to Z", () => {
  expect(
    folders([f("b/c/x.md"), f("a/y.md"), f("top.md"), f(".trash/old/z.md"), f("memory/rules.md")]),
  ).toEqual(["a", "b", "b/c"]);
});

test("Root first, its own folder ticked and off; a tap moves there", async () => {
  const c = new FakeClient().on("filesList", () => ({
    case: "files",
    value: { files: [f("notes/a.md"), f("outputs/b.md")] },
  }));
  const onMove = vi.fn();
  renderScreen(<MoveSheet project="p1" path="notes/a.md" onMove={onMove} onClose={() => {}} />, {
    client: c,
  });
  const rows = await screen.findAllByTestId("file-move-to");
  expect(rows.map((r) => r.textContent)).toEqual(["Root", "notes", "outputs"]);
  expect((rows[1] as HTMLButtonElement).disabled).toBe(true);
  await userEvent.click(rows[0] as HTMLElement);
  expect(onMove).toHaveBeenCalledWith("");
  expect(c.sentOf("filesList")).toEqual([{ project: "p1", recursive: true }]);
});
