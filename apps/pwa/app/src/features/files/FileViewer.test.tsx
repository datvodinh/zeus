import type { FileEntry } from "@app/protocol";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { ContextMenuHost } from "../../components/menu/ContextMenu.tsx";
import { uploads } from "../../components/upload/uploads.ts";
import { closeFile, openFile } from "../../lib/fileOpen.ts";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { FileHost } from "./FileViewer.tsx";
import { kindOf } from "./raw.ts";

const bodies = new Map<string, { body: string; type: string }>();
const fetched: string[] = [];

beforeEach(() => {
  bodies.clear();
  fetched.length = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      fetched.push(url);
      const b = bodies.get(new URL(url, "http://x").searchParams.get("path") ?? "");
      if (!b) return Promise.resolve(new Response("no", { status: 404 }));
      return Promise.resolve(new Response(b.body, { headers: { "Content-Type": b.type } }));
    }),
  );
  URL.createObjectURL = vi.fn(() => "blob:local");
  URL.revokeObjectURL = vi.fn();
});

afterEach(() => {
  act(() => closeFile());
  for (const it of uploads.items) uploads.remove(it.id);
  vi.unstubAllGlobals();
});

const entry = (path: string, over: Partial<FileEntry> = {}) =>
  ({
    path,
    name: path.split("/").at(-1),
    kind: "file",
    size: 2048n,
    version: 3,
    mime: "text/markdown",
    modifiedMs: 0n,
    by: { kind: "coordinator", threadId: "", threadTitle: "" },
    conflictOf: "",
    readOnly: false,
    deletedMs: 0n,
    ...over,
  }) as unknown as FileEntry;

function Toasts() {
  const t = useToast();
  return (
    <output data-testid="toast">
      {t?.text}
      {t?.action && (
        <button type="button" onClick={t.onAction}>
          {t.action}
        </button>
      )}
    </output>
  );
}

function show(c = new FakeClient(), repository = "") {
  renderScreen(
    <>
      <FileHost />
      <ContextMenuHost />
      <Toasts />
    </>,
    { client: c, projects: [project({ repository })] },
  );
  return c;
}

test("the kinds: Markdown, text that reads as UTF-8, a PDF, an image, else no preview", () => {
  const t = new TextEncoder();
  expect(kindOf("a.md", "", t.encode("# A")).kind).toBe("markdown");
  expect(kindOf("a.csv", "text/csv", t.encode("a,b")).kind).toBe("text");
  expect(kindOf("a.pdf", "application/pdf", t.encode("%PDF")).kind).toBe("pdf");
  expect(kindOf("a.bin", "image/png", t.encode("x")).kind).toBe("image");
  expect(kindOf("a.txt", "text/plain", new Uint8Array([0xff, 0xfe, 0xfd])).kind).toBe("none");
  expect(kindOf("a.zip", "application/zip", t.encode("PK")).kind).toBe("none");
});

test("Markdown opens over the window with who, where, version, time and size; close shuts it", async () => {
  bodies.set("outputs/plan.md", { body: "# Currency fix plan\n\nRefund first.", type: "text/markdown" });
  show();
  act(() => openFile({ project: "p1", path: "outputs/plan.md", entry: entry("outputs/plan.md") }));
  expect((await screen.findByTestId("file-markdown")).textContent).toContain("Currency fix plan");
  expect(screen.getByTestId("file-status").textContent).toBe("Coordinator · Outputs · v3 · 2 KB");
  await userEvent.click(screen.getByTestId("file-close"));
  expect(screen.queryByTestId("file-viewer")).toBeNull();
});

test("text opens at the line search found; a picture and a PDF show from their bytes", async () => {
  bodies.set("a.csv", { body: "x\ny\nacct_1Nx", type: "text/csv" });
  bodies.set("s.png", { body: "png", type: "image/png" });
  bodies.set("r.pdf", { body: "%PDF", type: "application/pdf" });
  show();
  act(() => openFile({ project: "p1", path: "a.csv", line: 3, entry: entry("a.csv", { mime: "text/csv" }) }));
  const text = await screen.findByTestId("file-text");
  expect(text.querySelector(".at")?.textContent).toBe("acct_1Nx");
  act(() => openFile({ project: "p1", path: "s.png", entry: entry("s.png", { mime: "image/png" }) }));
  expect((await screen.findByTestId("file-image")).querySelector("img")?.getAttribute("src")).toBe(
    "blob:local",
  );
  act(() => openFile({ project: "p1", path: "r.pdf", entry: entry("r.pdf") }));
  expect((await screen.findByTestId("file-pdf")).getAttribute("src")).toBe("blob:local");
});

test("a file that is gone says so with Try Again", async () => {
  show();
  act(() => openFile({ project: "p1", path: "gone.md", entry: entry("gone.md") }));
  expect((await screen.findByText("Couldn’t open gone.md")).textContent).toBeTruthy();
  expect(screen.getByText("It’s no longer there.")).toBeTruthy();
  expect(screen.getByTestId("try-again")).toBeTruthy();
});

test("Versions opens an older one by ?v=", async () => {
  bodies.set("p.md", { body: "now", type: "text/markdown" });
  const c = new FakeClient().on("fileVersions", () => ({
    case: "fileVersions",
    value: {
      versions: [
        { version: 3, by: { kind: "coordinator" }, atMs: 0n, size: 3n },
        { version: 2, by: { kind: "human" }, atMs: 0n, size: 4n },
      ],
    },
  }));
  show(c);
  act(() => openFile({ project: "p1", path: "p.md", entry: entry("p.md") }));
  await screen.findByTestId("file-markdown");
  await userEvent.click(screen.getByTestId("file-more"));
  await userEvent.click(screen.getByTestId("file-versions"));
  const rows = await screen.findAllByTestId("file-version");
  expect(rows[0]?.textContent).toContain("Current");
  await userEvent.click(rows[1] as HTMLElement);
  await waitFor(() => expect(fetched.at(-1)).toBe("/v1/files/p1/raw?path=p.md&v=2"));
});

test("Rename and Move send file.move; the status follows the new place", async () => {
  bodies.set("notes/a.md", { body: "a", type: "text/markdown" });
  bodies.set("notes/b.md", { body: "a", type: "text/markdown" });
  bodies.set("outputs/b.md", { body: "a", type: "text/markdown" });
  const c = new FakeClient()
    .on("fileMove", ({ to }: { to: string }) => ({ case: "file", value: entry(to) }))
    .on("filesList", () => ({
      case: "files",
      value: { files: [entry("notes/a.md"), entry("outputs/x.md"), entry("memory/rules.md")] },
    }));
  show(c);
  act(() => openFile({ project: "p1", path: "notes/a.md", entry: entry("notes/a.md") }));
  await screen.findByTestId("file-markdown");
  await userEvent.click(screen.getByTestId("file-more"));
  await userEvent.click(screen.getByTestId("file-rename"));
  const field = screen.getByTestId("file-rename-field");
  await userEvent.clear(field);
  await userEvent.type(field, "b.md{Enter}");
  await waitFor(() =>
    expect(c.sentOf("fileMove")).toEqual([{ project: "p1", from: "notes/a.md", to: "notes/b.md" }]),
  );
  expect(await screen.findByText("Renamed")).toBeTruthy();
  await userEvent.click(screen.getByTestId("file-more"));
  await userEvent.click(screen.getByTestId("file-move"));
  const to = await screen.findAllByTestId("file-move-to");
  expect(to.map((b) => b.textContent)).toEqual(["Root", "notes", "outputs"]);
  expect((to[1] as HTMLButtonElement).disabled).toBe(true);
  await userEvent.click(to[2] as HTMLElement);
  await waitFor(() =>
    expect(c.sentOf("fileMove").at(-1)).toEqual({ project: "p1", from: "notes/b.md", to: "outputs/b.md" }),
  );
  expect(screen.getByTestId("file-status").textContent).toContain("Outputs");
});

test("Delete closes the viewer with Undo, which restores it", async () => {
  bodies.set("a.md", { body: "a", type: "text/markdown" });
  const c = show();
  act(() => openFile({ project: "p1", path: "a.md", entry: entry("a.md") }));
  await screen.findByTestId("file-markdown");
  await userEvent.click(screen.getByTestId("file-more"));
  await userEvent.click(screen.getByTestId("file-delete"));
  await waitFor(() => expect(screen.queryByTestId("file-viewer")).toBeNull());
  expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: "a.md" }]);
  await userEvent.click(screen.getByRole("button", { name: "Undo" }));
  expect(c.sentOf("fileRestore")).toEqual([{ project: "p1", path: "a.md" }]);
});

test("Memory is read only: More has no Rename, Move or Delete", async () => {
  bodies.set("memory/rules.md", { body: "r", type: "text/markdown" });
  show();
  act(() =>
    openFile({ project: "p1", path: "memory/rules.md", entry: entry("memory/rules.md", { readOnly: true }) }),
  );
  await screen.findByTestId("file-markdown");
  await userEvent.click(screen.getByTestId("file-more"));
  expect(screen.getByTestId("file-versions")).toBeTruthy();
  expect(screen.queryByTestId("file-rename")).toBeNull();
  expect(screen.queryByTestId("file-delete")).toBeNull();
});

test("in a project with a repository git keeps the history: no Versions, and a delete has no Undo", async () => {
  bodies.set("notes/plan.md", { body: "# Plan", type: "text/markdown" });
  const c = new FakeClient().on("fileDelete", () => ({ case: undefined, value: undefined }));
  show(c, "acme/site");
  act(() => openFile({ project: "p1", path: "notes/plan.md", entry: entry("notes/plan.md") }));
  await screen.findByTestId("file-markdown");
  await userEvent.click(screen.getByTestId("file-more"));
  expect(screen.queryByTestId("file-versions")).toBeNull();
  await userEvent.click(screen.getByTestId("file-delete"));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Deleted"));
});

test("a conflict copy offers Delete Copy and Use This One (conflict.resolve)", async () => {
  bodies.set("t 2.md", { body: "b", type: "text/markdown" });
  const c = new FakeClient().on("conflictResolve", () => ({ case: "file", value: entry("t.md") }));
  show(c);
  act(() => openFile({ project: "p1", path: "t 2.md", entry: entry("t 2.md", { conflictOf: "t.md" }) }));
  expect(screen.getByTestId("file-status").textContent).toContain("Conflict copy");
  expect(screen.queryByTestId("file-ask")).toBeNull();
  await userEvent.click(screen.getByTestId("file-use-copy"));
  await waitFor(() =>
    expect(c.sentOf("conflictResolve")).toEqual([{ project: "p1", copyPath: "t 2.md", keep: "copy" }]),
  );
  expect(await screen.findByText("Using the copy")).toBeTruthy();
});

test("Ask in Chat puts the file on the project's composer and goes to the chat", async () => {
  bodies.set("outputs/plan.md", { body: "x", type: "text/markdown" });
  show();
  act(() => openFile({ project: "p1", path: "outputs/plan.md", entry: entry("outputs/plan.md") }));
  await userEvent.click(await screen.findByTestId("file-ask"));
  expect(uploads.tray("p1").map((it) => [it.path, it.state])).toEqual([["outputs/plan.md", "ready"]]);
  expect(location.pathname).toBe("/p/p1");
  expect(screen.queryByTestId("file-viewer")).toBeNull();
});
