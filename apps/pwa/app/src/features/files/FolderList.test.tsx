import { act, screen, waitFor, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { FolderList } from "./FolderList.tsx";
import { ordered } from "./order.ts";

const dir = (path: string, childCount = 1, over = {}) => ({
  path,
  name: path,
  kind: "dir",
  childCount,
  ...over,
});
const file = (path: string, ms: number, over = {}) => ({
  path,
  name: path.split("/").at(-1),
  kind: "file",
  size: 10n,
  modifiedMs: BigInt(ms),
  by: { kind: "coordinator" },
  ...over,
});

function client(recent = [file("outputs/plan.md", 3000)]) {
  return new FakeClient().on(
    "filesList",
    ({ prefix, recursive }: { prefix?: string; recursive?: boolean; order?: string; limit?: number }) => ({
      case: "files",
      value: {
        files: recursive
          ? recent
          : prefix === "memory"
            ? [file("memory/knowledge.md", 0), file("memory/rules.md", 0), file("memory/extra.md", 0)]
            : [
                dir("zeta"),
                dir("memory", 3, { readOnly: true }),
                dir("uploads"),
                dir("alpha"),
                dir("outputs"),
                dir(".trash", 2),
                file("README.md", 0, { readOnly: true }),
              ],
      },
    }),
  );
}

const names = (el: HTMLElement) => [...el.querySelectorAll(".fname")].map((n) => n.textContent);
const items = () => [...screen.getByTestId("file-menu").querySelectorAll("[role=menuitem]")];

test("the root: Recent (the four newest), the folders in order, its files and Recently Deleted", async () => {
  const c = client();
  renderScreen(<FolderList project="p1" dir="" onDir={() => {}} />, { client: c });
  const root = await screen.findByTestId("files-root");
  await within(root).findByText("Recent");
  const groups = root.querySelectorAll<HTMLElement>(".fgrp");
  expect(names(groups[0] as HTMLElement)).toEqual(["plan.md"]);
  expect(names(groups[1] as HTMLElement)).toEqual(["Outputs", "Uploads", "alpha", "zeta", "Memory"]);
  expect(names(groups[2] as HTMLElement)).toEqual(["README.md"]);
  expect(screen.getByTestId("files-deleted").textContent).toContain("Recently Deleted");
  expect(screen.getByTestId("files-deleted").textContent).toContain("2");
  expect(c.sentOf("filesList")).toContainEqual({
    project: "p1",
    recursive: true,
    order: "modified_desc",
    limit: 4,
  });
  expect(within(groups[1] as HTMLElement).getByText("From threads")).toBeTruthy();
  expect(within(groups[1] as HTMLElement).getByText("Read only")).toBeTruthy();
});

test("a folder: folders, then files newest first, each conflict copy under its original", () => {
  const list = [
    file("a/old.md", 1),
    file("a/totals 2.md", 5, { conflictOf: "a/totals.md" }),
    file("a/totals.md", 3),
    dir("a/sub"),
  ];
  expect(ordered(list as never).map((e) => e.path)).toEqual([
    "a/sub",
    "a/totals.md",
    "a/totals 2.md",
    "a/old.md",
  ]);
});

test("a new file appears live and lights up", async () => {
  const c = client();
  renderScreen(<FolderList project="p1" dir="" onDir={() => {}} />, { client: c });
  await screen.findByText("plan.md");
  expect(c.watched.has("files:p1")).toBe(true);
  c.on("filesList", ({ recursive }: { recursive?: boolean }) => ({
    case: "files",
    value: {
      files: recursive ? [file("uploads/d/new.png", 9000), file("outputs/plan.md", 3000)] : [dir("outputs")],
    },
  }));
  act(() => c.emit("files:p1"));
  const row = await screen.findByRole("button", { name: /new\.png/ }, { timeout: 2000 });
  await waitFor(() => expect(row.className).toContain("fresh"));
});

test("an empty project says so", async () => {
  const c = new FakeClient().on("filesList", () => ({ case: "files", value: { files: [] } }));
  renderScreen(<FolderList project="p1" dir="" onDir={() => {}} />, { client: c });
  expect((await screen.findByTestId("files-empty")).textContent).toBe("No files yet");
});

test("a right-click on a file offers Open, Download and Delete; a read-only file and a folder are never deleted", async () => {
  const { ContextMenuHost } = await import("../../components/menu/ContextMenu.tsx");
  const { fireEvent } = await import("@testing-library/react");
  const c = client().on("fileDelete", () => undefined);
  renderScreen(
    <>
      <FolderList project="p1" dir="" onDir={() => {}} />
      <ContextMenuHost />
    </>,
    { client: c },
  );
  const root = await screen.findByTestId("files-root");
  fireEvent.contextMenu(await within(root).findByText("plan.md"));
  expect(items().map((i) => i.textContent)).toEqual(["Open", "Download", "Delete"]);
  act(() => screen.getByTestId("hold-delete-file").click());
  await waitFor(() => expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: "outputs/plan.md" }]));
  fireEvent.contextMenu(within(root).getByText("README.md"));
  expect(items().map((i) => i.textContent)).toEqual(["Open", "Download"]);
  fireEvent.contextMenu(within(root).getByText("alpha"));
  expect(items().map((i) => i.textContent)).toEqual(["Open"]);
});
