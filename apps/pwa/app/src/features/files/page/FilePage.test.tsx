import type { FileEntry } from "@app/protocol";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { uploads } from "../../../components/upload/uploads.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { takeToastAction, useToast } from "../../../lib/toast.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { file, lists, rawFiles } from "../../../test/files.ts";
import { project, renderScreen } from "../../../test/render.tsx";
import { FilePage } from "./FilePage.tsx";

let raw: ReturnType<typeof rawFiles>;

beforeEach(() => {
  raw = rawFiles();
});

afterEach(() => {
  for (const it of uploads.items) uploads.remove(it.id);
  vi.unstubAllGlobals();
});

const Said = () => <output data-testid="toast">{useToast()?.text}</output>;

interface At {
  c?: FakeClient;
  entry?: FileEntry;
  line?: number;
  repository?: string;
  wide?: boolean;
}

function show(
  path: string,
  body?: string,
  { c = new FakeClient(), entry = file(path), line, repository = "", wide }: At = {},
) {
  if (body !== undefined) raw.bodies.set(path, { body, type: entry.mime });
  openFile({ project: "p1", path, line, entry });
  lists(c, () => [entry]);
  renderScreen(
    <>
      <FilePage project="p1" path={path} />
      <Said />
    </>,
    { client: c, projects: [project({ repository })], wide, place: wide ? "pane" : "main" },
  );
  return c;
}

const more = () => userEvent.click(screen.getByTestId("file-more"));

test("a document's first heading is its title, and its bar says the version and who made it", async () => {
  show("outputs/plan.md", "# Currency fix plan\n\nRefund first.", {
    entry: file("outputs/plan.md", { version: 3 }),
    wide: true,
  });
  const doc = await screen.findByTestId("file-markdown");
  expect(doc.querySelector("h1")?.textContent).toBe("Currency fix plan");
  expect(doc.textContent).toContain("Refund first.");
  expect(screen.getByTestId("file-name").textContent).toBe("plan.mdv3, Coordinator");
});

test("a search's line is marked, in a table too; a picture and a PDF show from their bytes", async () => {
  show("a.csv", "x\ny\nacct_1Nx", { entry: file("a.csv", { mime: "text/csv" }), line: 3 });
  expect((await screen.findByTestId("file-text")).querySelector(".at")?.textContent).toBe("acct_1Nx");
  show("s.png", "png", { entry: file("s.png", { mime: "image/png" }) });
  expect((await screen.findByTestId("file-image")).querySelector("img")?.getAttribute("src")).toBe(
    "blob:local",
  );
  show("r.pdf", "%PDF", { entry: file("r.pdf", { mime: "application/pdf" }) });
  expect((await screen.findByTestId("file-pdf")).getAttribute("src")).toBe("blob:local");
});

test("a file nothing here can show says so and can be downloaded", async () => {
  show("a.zip", "PK", { entry: file("a.zip", { mime: "application/zip" }) });
  expect((await screen.findByTestId("file-no-preview")).textContent).toBe("No preview for .zipDownload");
});

test("a file that can't be read says why, with Try Again; one that is gone says that", async () => {
  vi.mocked(fetch).mockResolvedValueOnce(new Response("no", { status: 503 }));
  show("a.md", "# Back");
  expect(await screen.findByText("Couldn’t open a.md")).toBeTruthy();
  expect(screen.getByText("The server isn’t responding.")).toBeTruthy();
  await userEvent.click(screen.getByTestId("try-again"));
  expect((await screen.findByTestId("file-markdown")).textContent).toBe("Back");
});

test("a file someone took away while you read says it is gone", async () => {
  const c = show("gone.md", undefined);
  expect(await screen.findByText("It’s no longer there.")).toBeTruthy();
  lists(c, () => []);
  act(() => c.emit("files:p1"));
  expect((await screen.findByTestId("gone")).textContent).toContain("This file is gone");
});

test("the title lists the versions, and an older one is read by its number", async () => {
  const c = new FakeClient().on("fileVersions", () => ({
    case: "fileVersions",
    value: { versions: [{ version: 3 }, { version: 2 }] },
  }));
  show("p.md", "now", { c, entry: file("p.md", { version: 3 }), wide: true });
  await screen.findByTestId("file-markdown");
  await userEvent.click(screen.getByRole("button", { name: "p.md, versions" }));
  const rows = await screen.findAllByTestId("file-version");
  expect(rows.map((r) => r.getAttribute("aria-checked"))).toEqual(["true", "false"]);
  await userEvent.click(rows[1] as HTMLElement);
  await waitFor(() => expect(raw.fetched.at(-1)).toBe("/v1/files/p1/raw?path=p.md&v=2"));
  expect(screen.getByTestId("file-name").textContent).toContain("v2");
});

test("a new name or folder moves the file, the page follows it, and Undo brings it back", async () => {
  const c = new FakeClient().on("fileMove", ({ to }: { to: string }) => ({ case: "file", value: file(to) }));
  show("notes/a.md", "a", { c });
  await screen.findByTestId("file-markdown");
  await more();
  await userEvent.click(screen.getByTestId("file-rename"));
  const field = screen.getByTestId<HTMLInputElement>("file-rename-field");
  expect([field.selectionStart, field.selectionEnd]).toEqual([0, 1]);
  await userEvent.clear(field);
  await userEvent.type(field, "b.md{Enter}");
  expect(c.sentOf("fileMove")).toEqual([{ project: "p1", from: "notes/a.md", to: "notes/b.md" }]);
  await waitFor(() => expect(location.pathname).toBe("/p/p1/file/notes%2Fb.md"));
  expect(screen.getByTestId("toast").textContent).toBe("Renamed");
  act(() => void takeToastAction());
  await waitFor(() => expect(location.pathname).toBe("/p/p1/file/notes%2Fa.md"));

  lists(c, () => [file("notes/a.md"), file("outputs/x.md"), file("memory/rules.md")]);
  await more();
  expect(screen.getByTestId("file-move").textContent).toBe("Movenotes");
  await userEvent.click(screen.getByTestId("file-move"));
  await waitFor(() => expect(screen.getAllByTestId("file-move-to")).toHaveLength(3));
  const to = screen.getAllByTestId("file-move-to");
  expect(to.map((b) => [b.textContent, b.getAttribute("aria-checked")])).toEqual([
    ["All Files", "false"],
    ["notes", "true"],
    ["outputs", "false"],
  ]);
  await userEvent.click(to[2] as HTMLElement);
  expect(c.sentOf("fileMove").at(-1)).toEqual({ project: "p1", from: "notes/a.md", to: "outputs/a.md" });
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Moved to outputs"));
});

test("Delete leaves the page, with Undo", async () => {
  const c = show("a.md", "a");
  await more();
  await userEvent.click(screen.getByTestId("file-delete"));
  await waitFor(() => expect(location.pathname).not.toBe("/p/p1/file/a.md"));
  expect(c.sentOf("fileDelete")).toEqual([{ project: "p1", path: "a.md" }]);
  act(() => void takeToastAction());
  await waitFor(() => expect(c.sentOf("fileRestore")).toEqual([{ project: "p1", path: "a.md" }]));
});

test("in a project with a repository git keeps the history: no versions, and a delete has no Undo", async () => {
  const entry = file("notes/plan.md", { version: 2 });
  const c = show("notes/plan.md", "# Plan", { entry, repository: "acme/site" });
  await more();
  expect(screen.queryByTestId("file-versions")).toBeNull();
  await userEvent.click(screen.getByTestId("file-delete"));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Deleted"));
  expect(takeToastAction()).toBe(false);
  expect(c.sentOf("fileDelete")).toHaveLength(1);
});

test("what only the app writes can be read and downloaded, nothing more", async () => {
  show("memory/rules.md", "# Rules", { repository: "acme/site" });
  await more();
  const items = screen.getAllByRole("menuitem").map((i) => i.textContent);
  expect(items).toEqual(["Download2 KB"]);
});

test("a conflict copy is used or deleted, and is not asked about", async () => {
  const c = new FakeClient().on("conflictResolve", () => ({ case: "file", value: file("t.md") }));
  show("t 2.md", "b", { c, entry: file("t 2.md", { conflictOf: "t.md" }) });
  expect(screen.queryByRole("textbox", { name: "Ask about it" })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Use This One" }));
  expect(c.sentOf("conflictResolve")).toEqual([{ project: "p1", copyPath: "t 2.md", keep: "copy" }]);
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("This one is used now"));
});

test("a deleted file is read as it was, and Restore brings it back", async () => {
  const c = new FakeClient().on("fileRestore", () => ({ case: "file", value: file("old.md") }));
  show(".trash/old.md", "# Old", { c });
  await userEvent.click(screen.getByRole("button", { name: "Restore" }));
  await waitFor(() => expect(c.sentOf("fileRestore")).toEqual([{ project: "p1", path: ".trash/old.md" }]));
  await waitFor(() => expect(location.pathname).not.toContain("trash"));
});

test("a question about it goes to the project's chat with the file", async () => {
  const c = show("outputs/plan.md", "x");
  await userEvent.type(screen.getByRole("textbox", { name: "Ask about it" }), "Is it done?");
  await userEvent.click(screen.getByRole("button", { name: "Send" }));
  expect(location.pathname).toBe("/p/p1");
  await waitFor(() =>
    expect(c.sentOf("chatSend")).toMatchObject([
      {
        project: "p1",
        text: "Is it done?",
        attachments: [{ ref: { case: "path", value: "outputs/plan.md" } }],
      },
    ]),
  );
});
