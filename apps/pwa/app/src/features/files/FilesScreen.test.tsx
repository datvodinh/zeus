import { act, cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { dir, file, lists } from "../../test/files.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView } from "../../test/vm.ts";
import { FilesScreen, newest } from "./FilesScreen.tsx";

const at = (ms: number) => ({ modifiedMs: BigInt(ms) });

test("what threads made is one list, the newest first, without folders and what only the app writes", () => {
  const made = newest(
    [artifactVm({ name: "board", updatedMs: 5 }), artifactVm({ name: "old", updatedMs: 1 })],
    [file("outputs/plan.md", at(9)), file("memory/rules.md", at(8)), dir("docs"), file("a.csv", at(3))],
  );
  expect(made.map((m) => m.key)).toEqual(["f:outputs/plan.md", "a:board", "f:a.csv", "a:old"]);
});

test("cards on a phone, rows on the desk, and All Files under them", async () => {
  const c = lists(new FakeClient(), () => [file("outputs/plan.md", at(9))]);
  c.chats.set("p1", chatView({ project: "p1", artifacts: [artifactVm()] }));
  renderScreen(<FilesScreen project="p1" />, { client: c });
  expect((await screen.findByTestId("file-row")).className).toBe("file press");
  cleanup();
  renderScreen(<FilesScreen project="p1" />, { client: c, wide: true });
  expect((await screen.findByTestId("file-row")).className).toBe("frow");
  expect(screen.getByTestId("artifact-open").textContent).toContain("Q4 plan");
  await userEvent.click(screen.getByRole("button", { name: "All Files" }));
  expect(location.pathname).toBe("/p/p1/files/all");
});

test("a file that arrives while you look lights up", async () => {
  let files = [file("outputs/plan.md", at(1))];
  const c = lists(new FakeClient(), () => files);
  renderScreen(<FilesScreen project="p1" />, { client: c });
  await screen.findByTestId("file-row");
  expect(c.watched.has("files:p1")).toBe(true);
  files = [file("uploads/new.png", at(2)), ...files];
  act(() => c.emit("files:p1"));
  await waitFor(() =>
    expect(screen.getAllByTestId("file-row").map((r) => r.className)).toEqual([
      "file press fresh",
      "file press",
    ]),
  );
});

test("a project with nothing made says so, with All Files only when there is something in it", async () => {
  renderScreen(<FilesScreen project="p1" />, { client: lists(new FakeClient(), () => []) });
  expect((await screen.findByTestId("files-empty")).textContent).toBe("No files yet");
  cleanup();
  renderScreen(<FilesScreen project="p1" />, { client: lists(new FakeClient(), () => [file("README.md")]) });
  expect((await screen.findByTestId("files-empty")).textContent).toBe("No files yetAll Files");
});

test("a list that can't be read says why", async () => {
  const c = new FakeClient().fail("filesList", "internal", "The machine is off");
  renderScreen(<FilesScreen project="p1" />, { client: c });
  expect((await screen.findByTestId("files-failed")).textContent).toContain("The machine is off");
});
