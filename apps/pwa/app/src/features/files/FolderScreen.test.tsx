import { cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { uploads } from "../../components/upload/uploads.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { dir, file, lists } from "../../test/files.ts";
import { renderScreen } from "../../test/render.tsx";
import { FolderScreen } from "./FolderScreen.tsx";

const client = () => lists(new FakeClient(), () => [file("docs/a b.txt"), dir("docs/old", 2)]);

test.each([
  ["docs/old", "old", "/p/p1/files/all/docs"],
  ["docs", "docs", "/p/p1/files"],
])("the folder %s is a page of its own, and Back goes one up", async (path, title, back) => {
  renderScreen(<FolderScreen project="p1" dir={path} />, { client: client() });
  expect(screen.getByTestId("title").textContent).toBe(title);
  await userEvent.click(screen.getByTestId("back"));
  expect(location.pathname).toBe(back);
});

test("only a folder you may write in takes files: one is uploaded, then put there", async () => {
  const c = client().on("fileMove", ({ to }: { to: string }) => ({ case: "file", value: file(to) }));
  vi.spyOn(uploads, "put").mockResolvedValue({ path: "uploads/d1/plan.md" } as never);
  renderScreen(<FolderScreen project="p1" dir="docs" />, { client: c });
  await userEvent.upload(screen.getByTestId("add-file-input"), new File(["x"], "plan.md"));
  await waitFor(() =>
    expect(c.sentOf("fileMove")).toEqual([{ project: "p1", from: "uploads/d1/plan.md", to: "docs/plan.md" }]),
  );
  for (const closed of ["memory", ".trash"]) {
    cleanup();
    renderScreen(<FolderScreen project="p1" dir={closed} />, { client: client() });
    expect(screen.queryByTestId("add-file")).toBeNull();
  }
});
