import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { dir, file, lists } from "../../test/files.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView } from "../../test/vm.ts";
import { FolderList } from "./FolderList.tsx";

const at = (path: string) => file(path, { modifiedMs: 0n });

const newest = [
  file("docs/plan.md", { modifiedMs: 9n }),
  file("notes.md", { modifiedMs: 7n }),
  file("memory/rules.md", { modifiedMs: 8n }),
  file("outputs/a.csv", { modifiedMs: 5n }),
  file("outputs/b.csv", { modifiedMs: 4n }),
  file("zeta/c.md", { modifiedMs: 3n }),
];

function client() {
  return lists(new FakeClient(), ({ prefix, recursive }) => {
    if (recursive) return newest;
    if (prefix === "memory") return [at("memory/extra.md"), at("memory/knowledge.md"), at("memory/rules.md")];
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
  }).on("outputList", () => ({ case: "outputs", value: { outputs: [] } }));
}

const lit = (id: string) =>
  screen.getAllByTestId(id).map((r) => [r.dataset.path, r.classList.contains("fresh")]);
const names = (el: HTMLElement) => [...el.querySelectorAll(".sec, .t-strong")].map((n) => n.textContent);
const shown = () =>
  screen.getAllByTestId("artifact-open").map((a) => a.querySelector(".t-strong")?.textContent);
const items = () =>
  within(screen.getByTestId("file-menu"))
    .getAllByRole("menuitem")
    .map((i) => i.textContent);

test("the top: the four newest, the folders in their order, what was made, the files, and Recently Deleted last", async () => {
  const c = client();
  c.chats.set("p1", chatView({ project: "p1", artifacts: [artifactVm()] }));
  renderScreen(<FolderList project="p1" />, { client: c });
  const root = await screen.findByTestId("files-root");
  expect(names(root)).toEqual([
    "Recent",
    "plan.md",
    "notes.md",
    "a.csv",
    "b.csv",
    "Folders",
    "From agents",
    "docs",
    "zeta",
    "Memory",
    "Artifacts",
    "Q4 plan",
    "Files",
    "notes.md",
    "README.md",
    "Recently Deleted",
  ]);
  expect(root.querySelector("img, iframe")).toBeNull();
  await userEvent.click(within(root).getByText("docs"));
  expect(location.pathname).toBe("/p/p1/files/all/docs");
});

test("many artifacts show the newest five until you ask for all", async () => {
  const c = client();
  const artifacts = Array.from({ length: 8 }, (_, i) =>
    artifactVm({ name: `a${i}`, title: `Page ${i}`, updatedMs: i }),
  );
  c.chats.set("p1", chatView({ project: "p1", artifacts }));
  renderScreen(<FolderList project="p1" />, { client: c });
  await screen.findByTestId("files-root");
  expect(shown()).toEqual(["Page 7", "Page 6", "Page 5", "Page 4", "Page 3"]);
  await userEvent.click(screen.getByRole("button", { name: "3 more" }));
  expect(shown()).toHaveLength(8);
});

test("Memory names its known files first", async () => {
  renderScreen(<FolderList project="p1" dir="memory" />, { client: client() });
  expect(names(await screen.findByTestId("files-folder"))).toEqual(["Rules", "Knowledge", "extra.md"]);
});

test("a search shows only where there is much to look through, and finds in the whole project", async () => {
  const c = client().on("filesSearch", () => ({ case: "fileSearch", value: { names: [], lines: [] } }));
  c.chats.set("p1", chatView({ project: "p1", artifacts: [artifactVm()] }));
  renderScreen(<FolderList project="p1" />, { client: c });
  const field = await screen.findByTestId("files-search");
  await userEvent.type(field, "acct");
  expect((await screen.findByTestId("files-none")).textContent).toBe("Nothing for “acct”");
  expect(c.sentOf("filesSearch").at(-1)).toEqual({ project: "p1", query: "acct", limit: 20 });
  await userEvent.clear(field);
  await userEvent.type(field, "q4");
  expect(await screen.findByTestId("artifact-open")).toBeTruthy();
  cleanup();
  renderScreen(<FolderList project="p1" />, { client: lists(client(), () => [file("a.md")]) });
  await screen.findByTestId("file-row");
  expect(screen.queryByTestId("files-search")).toBeNull();
});

test("a file that arrives while you look lights up", async () => {
  let files = [file("a.md", { modifiedMs: 1n })];
  const c = lists(client(), () => files);
  renderScreen(<FolderList project="p1" />, { client: c });
  await screen.findByTestId("file-row");
  expect(c.watched.has("files:p1")).toBe(true);
  files = [file("b.png", { modifiedMs: 2n }), ...files];
  act(() => c.emit("files:p1"));
  await waitFor(() =>
    expect([lit("file-recent"), lit("file-row")]).toEqual([
      [
        ["b.png", true],
        ["a.md", false],
      ],
      [
        ["a.md", false],
        ["b.png", true],
      ],
    ]),
  );
});

test("a held file offers Open, Download and Delete; what only the app writes and a folder are never deleted", async () => {
  localStorage.setItem("e2eUndoSeconds", "0.05");
  const c = client().on("fileDelete", () => undefined);
  renderScreen(<FolderList project="p1" />, { client: c });
  const root = await screen.findByTestId("files-root");
  const notes = within(root)
    .getAllByTestId("file-row")
    .find((r) => r.dataset.path === "notes.md");
  fireEvent.contextMenu(notes as HTMLElement);
  expect(items()).toEqual(["Open", "Download", "Delete"]);
  act(() => screen.getByTestId("hold-delete-file").click());
  await waitFor(() => expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: "notes.md" }]));
  fireEvent.contextMenu(within(root).getByText("README.md"));
  expect(items()).toEqual(["Open", "Download"]);
  fireEvent.contextMenu(within(root).getByText("docs"));
  expect(items()).toEqual(["Open"]);
});

test("a project with nothing in it says so, and so does an empty folder", async () => {
  const c = lists(new FakeClient(), () => []);
  renderScreen(<FolderList project="p1" />, { client: c });
  expect((await screen.findByTestId("files-empty")).textContent).toBe("No files yet");
  cleanup();
  renderScreen(<FolderList project="p1" dir="docs" />, { client: c });
  expect((await screen.findByTestId("files-empty")).textContent).toBe("Nothing in this folder");
});

test("a list that can't be read says why, but the artifacts still show", async () => {
  const c = new FakeClient().fail("filesList", "internal", "The disk is gone");
  renderScreen(<FolderList project="p1" />, { client: c });
  expect((await screen.findByTestId("files-failed")).textContent).toContain("The disk is gone");
  cleanup();
  c.chats.set("p1", chatView({ project: "p1", artifacts: [artifactVm()] }));
  renderScreen(<FolderList project="p1" />, { client: c });
  expect(await screen.findByTestId("artifact-open")).toBeTruthy();
});
