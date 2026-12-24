import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../../test/fakeClient.ts";
import { file, lists } from "../../../test/files.ts";
import { renderScreen } from "../../../test/render.tsx";
import { Trash } from "./Trash.tsx";

const day = 86_400_000;

function client() {
  const now = Date.now();
  const gone = (path: string, days: number, kind: string) =>
    file(path, { deletedMs: BigInt(now - days * day), by: { kind } });
  return lists(new FakeClient(), () => [
    gone(".trash/old.md", 29, "human"),
    gone(".trash/new.md", 0, "coordinator"),
  ]).on("fileRestore", () => ({ case: "file", value: { path: "new.md" } }));
}

test("the newest is first, each says who and for how long, and Restore puts one back", async () => {
  const c = client();
  renderScreen(<Trash project="p1" />, { client: c });
  const rows = await screen.findAllByTestId("file-row");
  expect(rows.map((r) => r.textContent)).toEqual([
    "new.mdCoordinator, 30 days left",
    "old.mdYou, 1 day left",
  ]);
  await userEvent.click(screen.getAllByTestId("file-restore")[0] as HTMLElement);
  await waitFor(() => expect(c.sentOf("fileRestore")).toEqual([{ project: "p1", path: ".trash/new.md" }]));
});

test("a held row can be deleted for good: it goes at once and is sent when Undo has passed", async () => {
  localStorage.setItem("e2eUndoSeconds", "0.05");
  const c = client();
  renderScreen(<Trash project="p1" />, { client: c });
  fireEvent.contextMenu((await screen.findAllByTestId("file-row"))[1] as HTMLElement);
  await userEvent.click(screen.getByTestId("hold-delete-now"));
  expect(screen.getAllByTestId("file-row")).toHaveLength(1);
  await waitFor(() => expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: ".trash/old.md" }]));
});

test("nothing deleted says so", async () => {
  renderScreen(<Trash project="p1" />, { client: lists(new FakeClient(), () => []) });
  expect((await screen.findByTestId("files-trash")).textContent).toBe("Nothing was deleted");
});
