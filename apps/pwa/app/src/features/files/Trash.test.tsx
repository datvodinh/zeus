import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { ContextMenuHost } from "../../components/menu/ContextMenu.tsx";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { daysLeft } from "./order.ts";
import { Trash } from "./Trash.tsx";

const day = 86_400_000;

function client() {
  const now = Date.now();
  return new FakeClient()
    .on("filesList", () => ({
      case: "files",
      value: {
        files: [
          {
            path: ".trash/old.md",
            name: "old.md",
            kind: "file",
            deletedMs: BigInt(now - 10 * day),
            by: { kind: "human" },
          },
          {
            path: ".trash/new.md",
            name: "new.md",
            kind: "file",
            deletedMs: BigInt(now),
            by: { kind: "coordinator" },
          },
        ],
      },
    }))
    .on("fileRestore", () => ({ case: "file", value: { path: "new.md" } }));
}

test("days left count down from 30 and never below 1", () => {
  expect(daysLeft(0, 0)).toBe(30);
  expect(daysLeft(0, 10 * day + 5)).toBe(20);
  expect(daysLeft(0, 40 * day)).toBe(1);
});

test("Recently Deleted lists the newest deleted first with the days left", async () => {
  const c = client();
  renderScreen(<Trash project="p1" />, { client: c });
  const rows = await screen.findAllByTestId("file-row");
  expect(rows.map((r) => r.textContent)).toEqual([
    expect.stringContaining("Coordinator · 30 days left"),
    expect.stringContaining("You · 20 days left"),
  ]);
  expect(c.sentOf("filesList")).toEqual([{ project: "p1", prefix: ".trash", recursive: true }]);
});

test("Restore from a row's button puts it back", async () => {
  const c = client();
  renderScreen(<Trash project="p1" />, { client: c });
  const buttons = await screen.findAllByTestId("file-restore");
  await userEvent.click(buttons[0] as HTMLElement);
  await waitFor(() => expect(c.sentOf("fileRestore")).toEqual([{ project: "p1", path: ".trash/new.md" }]));
});

test("the row's menu has Restore and Delete Now", async () => {
  const c = client();
  renderScreen(
    <>
      <Trash project="p1" />
      <ContextMenuHost />
    </>,
    { client: c },
  );
  const rows = await screen.findAllByTestId("file-row");
  await userEvent.pointer({ keys: "[MouseRight]", target: rows[1] as HTMLElement });
  await userEvent.click(screen.getByTestId("hold-delete-now"));
  await waitFor(() => expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: ".trash/old.md" }]));
});

test("nothing deleted says so", async () => {
  const c = new FakeClient().on("filesList", () => ({ case: "files", value: { files: [] } }));
  renderScreen(<Trash project="p1" />, { client: c });
  expect((await screen.findByTestId("files-trash")).textContent).toBe("Nothing deleted");
});
