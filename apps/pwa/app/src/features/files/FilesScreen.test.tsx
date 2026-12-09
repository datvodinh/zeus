import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { FilesScreen } from "./FilesScreen.tsx";

function client(): FakeClient {
  return new FakeClient()
    .on("filesList", ({ prefix }: { prefix: string }) => ({
      case: "files",
      value: {
        files:
          prefix === ""
            ? [
                { path: "docs/", name: "docs", kind: "dir", childCount: 1 },
                { path: "notes.md", name: "notes.md", kind: "file", size: 2048n, modifiedMs: 0n },
              ]
            : prefix === "docs/"
              ? [{ path: "docs/a b.txt", name: "a b.txt", kind: "file", size: 12n, modifiedMs: 0n }]
              : [],
      },
    }))
    .on("machineList", () => ({ case: "machines", value: { machines: [] } }));
}

test("lists the project's folder: a folder with its count, a file with its size and a raw link", async () => {
  const c = renderScreen(<FilesScreen project="p1" />, { client: client() });
  const rows = await screen.findAllByTestId("file-row");
  expect(rows).toHaveLength(2);
  expect(rows[0]?.textContent).toContain("docs");
  expect(rows[0]?.textContent).toContain("1 file");
  expect(rows[1]?.textContent).toContain("2 KB");
  expect(rows[1]?.getAttribute("href")).toBe("/v1/files/p1/raw?path=notes.md");
  expect(c.sentOf("filesList")[0]).toEqual({ project: "p1", prefix: "" });
});

test("opening a folder asks for its prefix, shows the path and Up goes back to the top", async () => {
  const user = userEvent.setup();
  const c = renderScreen(<FilesScreen project="p1" />, { client: client() });
  await user.click(await screen.findByRole("button", { name: /docs/ }));
  const link = await screen.findByRole("link", { name: /a b\.txt/ });
  expect(link.getAttribute("href")).toBe("/v1/files/p1/raw?path=docs%2Fa%20b.txt");
  expect(screen.getByTestId("files-path").textContent).toContain("/ docs");
  expect(c.sentOf("filesList").at(-1)).toEqual({ project: "p1", prefix: "docs/" });
  await user.click(screen.getByRole("button", { name: "Up" }));
  await screen.findByRole("link", { name: /notes\.md/ });
  expect(c.sentOf("filesList").at(-1)).toEqual({ project: "p1", prefix: "" });
});

test("an empty folder says so once the list has loaded", async () => {
  const c = new FakeClient().on("filesList", () => ({ case: "files", value: { files: [] } }));
  renderScreen(<FilesScreen project="p1" />, { client: c });
  expect(screen.queryByTestId("files-empty")).toBeNull();
  expect((await screen.findByTestId("files-empty")).textContent).toBe("No files here yet");
});

test("only an approved, online, non-production worker with an editor is offered for VS Code", async () => {
  const c = client().on("machineList", () => ({
    case: "machines",
    value: {
      machines: [
        { id: "m1", name: "Studio", editor: true, online: true, status: "approved", env: "dev" },
        { id: "m2", name: "Prod", editor: true, online: true, status: "approved", env: "prod" },
        { id: "m3", name: "Asleep", editor: true, online: false, status: "approved", env: "dev" },
        { id: "m4", name: "Waiting", editor: true, online: true, status: "pending", env: "dev" },
        { id: "m5", name: "Plain", editor: false, online: true, status: "approved", env: "dev" },
      ],
    },
  }));
  renderScreen(<FilesScreen project="p1" />, { client: c });
  const where = await screen.findByTestId("files-where");
  expect(
    within(where)
      .getAllByTestId("files-editor")
      .map((b) => b.textContent),
  ).toEqual(["VS Code on Studio"]);
});
