import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { uploads } from "../../components/upload/uploads.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { dir, file, lists } from "../../test/files.ts";
import { renderScreen } from "../../test/render.tsx";
import { AllFilesScreen } from "./AllFilesScreen.tsx";

const at = (path: string) => file(path, { modifiedMs: 0n });

function client(machines: object[] = []) {
  return lists(new FakeClient(), ({ prefix }) => {
    if (prefix === "memory") return [at("memory/extra.md"), at("memory/knowledge.md"), at("memory/rules.md")];
    if (prefix === "docs") return [at("docs/a b.txt"), dir("docs/old", 2)];
    if (prefix) return [];
    return [
      dir("zeta"),
      dir("memory", 3, { readOnly: true }),
      dir("docs", 2),
      dir("outputs"),
      dir(".trash", 2),
      at("README.md"),
      at("notes.md"),
    ];
  })
    .on("machineList", () => ({ case: "machines", value: { machines } }))
    .on("outputList", () => ({ case: "outputs", value: { outputs: [] } }));
}

const names = (el: HTMLElement) => [...el.querySelectorAll(".t-strong")].map((n) => n.textContent);
const items = () =>
  within(screen.getByTestId("file-menu"))
    .getAllByRole("menuitem")
    .map((i) => i.textContent);

test("the top: folders in their order, the files, and Recently Deleted last", async () => {
  renderScreen(<AllFilesScreen project="p1" />, { client: client(), wide: true });
  expect(names(await screen.findByTestId("files-root"))).toEqual([
    "Outputs",
    "docs",
    "zeta",
    "Memory",
    "notes.md",
    "README.md",
    "Recently Deleted",
  ]);
  expect(screen.getByTestId("title").textContent).toBe("All Files");
});

test("a folder opens as its own page, Back goes one up, and only a folder you may write in takes files", async () => {
  renderScreen(<AllFilesScreen project="p1" />, { client: client() });
  await userEvent.click(await screen.findByRole("button", { name: /docs/ }));
  expect(location.pathname).toBe("/p/p1/files/all/docs");
  cleanup();
  const c = renderScreen(<AllFilesScreen project="p1" dir="docs" />, { client: client() });
  expect(names(await screen.findByTestId("files-folder"))).toEqual(["old", "a b.txt"]);
  expect(c.sentOf("filesList")).toEqual([{ project: "p1", prefix: "docs" }]);
  expect(screen.getByTestId("add-file")).toBeTruthy();
  await userEvent.click(screen.getByTestId("back"));
  expect(location.pathname).toBe("/p/p1/files/all");
});

test("a file added in a folder is uploaded, then put there", async () => {
  const c = client().on("fileMove", ({ to }: { to: string }) => ({ case: "file", value: file(to) }));
  vi.spyOn(uploads, "put").mockResolvedValue({ path: "uploads/d1/plan.md" } as never);
  renderScreen(<AllFilesScreen project="p1" dir="docs" />, { client: c });
  await userEvent.upload(screen.getByTestId("add-file-input"), new File(["x"], "plan.md"));
  await waitFor(() =>
    expect(c.sentOf("fileMove")).toEqual([{ project: "p1", from: "uploads/d1/plan.md", to: "docs/plan.md" }]),
  );
});

test("Memory names its known files first, and takes none", async () => {
  renderScreen(<AllFilesScreen project="p1" dir="memory" />, { client: client() });
  expect(names(await screen.findByTestId("files-folder"))).toEqual(["Rules", "Knowledge", "extra.md"]);
  expect(screen.queryByTestId("add-file")).toBeNull();
});

test("a search shows only where there is much to look through, and finds in the whole project", async () => {
  const c = client().on("filesSearch", () => ({ case: "fileSearch", value: { names: [], lines: [] } }));
  renderScreen(<AllFilesScreen project="p1" />, { client: c });
  await userEvent.type(await screen.findByTestId("files-search"), "acct");
  expect((await screen.findByTestId("files-none")).textContent).toBe("Nothing for “acct”");
  expect(c.sentOf("filesSearch").at(-1)).toEqual({ project: "p1", query: "acct", limit: 20 });
  cleanup();
  renderScreen(<AllFilesScreen project="p1" />, { client: lists(client(), () => [file("a.md")]) });
  await screen.findByTestId("file-row");
  expect(screen.queryByTestId("files-search")).toBeNull();
});

test("an approved machine that is on and has an editor opens the project in it", async () => {
  const studio = { id: "m1", name: "Studio", editor: true, online: true, status: "approved" };
  renderScreen(<AllFilesScreen project="p1" />, { client: client([studio]) });
  await userEvent.click(await screen.findByTestId("files-more"));
  await userEvent.click(screen.getByTestId("files-editor"));
  expect(location.pathname).toBe("/p/p1/editor");
});

test.each([
  ["off", { online: false, status: "approved", editor: true }],
  ["not approved", { online: true, status: "pending", editor: true }],
  ["without an editor", { online: true, status: "approved", editor: false }],
])("a machine that is %s offers no editor", async (_, m) => {
  const c = client([{ id: "m1", name: "Studio", ...m }]);
  renderScreen(<AllFilesScreen project="p1" />, { client: c });
  await screen.findByTestId("files-root");
  await waitFor(() => expect(c.sentOf("machineList")).toHaveLength(1));
  expect(screen.queryByTestId("files-more")).toBeNull();
});

test("a held file offers Open, Download and Delete; what only the app writes and a folder are never deleted", async () => {
  localStorage.setItem("e2eUndoSeconds", "0.05");
  const c = client().on("fileDelete", () => undefined);
  renderScreen(<AllFilesScreen project="p1" />, { client: c });
  const root = await screen.findByTestId("files-root");
  fireEvent.contextMenu(within(root).getByText("notes.md"));
  expect(items()).toEqual(["Open", "Download", "Delete"]);
  act(() => screen.getByTestId("hold-delete-file").click());
  await waitFor(() => expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: "notes.md" }]));
  fireEvent.contextMenu(within(root).getByText("README.md"));
  expect(items()).toEqual(["Open", "Download"]);
  fireEvent.contextMenu(within(root).getByText("docs"));
  expect(items()).toEqual(["Open"]);
});
