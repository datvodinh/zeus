import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { FilesScreen } from "./FilesScreen.tsx";

function client(): FakeClient {
  return new FakeClient()
    .on("filesList", ({ prefix, recursive }: { prefix?: string; recursive?: boolean }) => ({
      case: "files",
      value: {
        files: recursive
          ? []
          : !prefix
            ? [
                { path: "docs", name: "docs", kind: "dir", childCount: 1 },
                { path: "notes.md", name: "notes.md", kind: "file", size: 2048n, modifiedMs: 0n },
              ]
            : prefix === "docs"
              ? [{ path: "docs/a b.txt", name: "a b.txt", kind: "file", size: 12n, modifiedMs: 0n }]
              : [],
      },
    }))
    .on("machineList", () => ({ case: "machines", value: { machines: [] } }));
}

test("lists the project's root: a folder with its count, a file with its size", async () => {
  const c = renderScreen(<FilesScreen project="p1" />, { client: client() });
  const folder = await screen.findByTestId("file-folder");
  expect(folder.textContent).toContain("docs");
  expect(folder.textContent).toContain("1");
  expect(screen.getByTestId("file-row").textContent).toContain("2 KB");
  expect(c.sentOf("filesList")).toContainEqual({ project: "p1", prefix: "" });
  expect(screen.getByTestId("files-path").textContent).toContain("Site");
});

test("opening a folder asks for its prefix, shows its name, and Up goes back", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<FilesScreen project="p1" />, { client: client() });
  await user.click(await screen.findByTestId("file-folder"));
  expect((await screen.findByTestId("file-row")).textContent).toContain("a b.txt");
  expect(screen.getByTestId("files-path").textContent).toContain("/ docs");
  expect(c.sentOf("filesList").at(-1)).toEqual({ project: "p1", prefix: "docs" });
  await user.click(screen.getByRole("button", { name: "Up" }));
  await screen.findByTestId("file-folder");
});

test("the search button opens search, and Cancel comes back to the list", async () => {
  const user = userEvent.setup();
  renderScreen(<FilesScreen project="p1" />, { client: client() });
  await user.click(await screen.findByTestId("files-search"));
  expect(screen.getByTestId("search-token").textContent).toBe("Site");
  await user.click(screen.getByTestId("search-cancel"));
  await screen.findByTestId("file-folder");
});

test("the Files header has no Add File: the Overview's plus carries it at every width", async () => {
  renderScreen(<FilesScreen project="p1" />, { client: client() });
  await screen.findByTestId("file-folder");
  expect(screen.queryByTestId("add-file")).toBeNull();
});

const machines = (list: object[]) => ({ case: "machines" as const, value: { machines: list } });

test("Files is a list, with Open in Editor when an approved, online worker offers an editor", async () => {
  const c = client().on("machineList", () =>
    machines([{ id: "m1", name: "Studio", editor: true, online: true, status: "approved" }]),
  );
  renderScreen(<FilesScreen project="p1" />, { client: c });
  await userEvent.click(await screen.findByTestId("files-editor"));
  expect(location.pathname).toBe("/p/p1/editor");
  expect(screen.queryByTestId("editor-frame")).toBeNull();
});

test.each([
  ["off", { online: false, status: "approved", editor: true }],
  ["not approved", { online: true, status: "pending", editor: true }],
  ["without an editor", { online: true, status: "approved", editor: false }],
])("a worker that is %s offers no editor", async (_, m) => {
  const c = client().on("machineList", () => machines([{ id: "m1", name: "Studio", ...m }]));
  renderScreen(<FilesScreen project="p1" />, { client: c });
  await screen.findByTestId("files-list");
  await new Promise((r) => setTimeout(r, 20));
  expect(screen.queryByTestId("files-editor")).toBeNull();
});
