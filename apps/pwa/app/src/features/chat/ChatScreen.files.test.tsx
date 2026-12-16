import type { Item } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { ContextMenuHost } from "../../components/menu/ContextMenu.tsx";
import { uploads } from "../../components/upload/uploads.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView } from "../../test/vm.ts";
import { ChatScreen } from "./ChatScreen.tsx";

afterEach(() => {
  for (const it of uploads.items) uploads.remove(it.id);
});

const mine = (files: { path: string; size: number; mime: string }[], text = ""): Item => ({
  type: "message",
  id: "m1",
  tsMs: 1,
  author: "human",
  authorName: "You",
  text,
  threadRefs: [],
  approvalRefs: [],
  outputs: [],
  files,
  artifacts: [],
  thread: "",
  threadTitle: "",
});

function client() {
  return new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: { coordinatorHosts: [] } }))
    .on("filesList", ({ prefix }: { prefix: string }) => ({
      case: "files",
      value: {
        files:
          prefix === ""
            ? [{ path: "outputs", name: "outputs", kind: "dir", childCount: 1 }]
            : [
                {
                  path: "outputs/refunds.csv",
                  name: "refunds.csv",
                  kind: "file",
                  size: 40n,
                  mime: "text/csv",
                  modifiedMs: 0n,
                },
              ],
      },
    }));
}

test("a project file from the plus goes in the tray, and Send carries it with no words", async () => {
  const user = userEvent.setup();
  const c = client();
  renderScreen(
    <>
      <ChatScreen project="p1" />
      <ContextMenuHost />
    </>,
    { client: c },
  );
  await user.click(screen.getByTestId("composer-plus"));
  expect(screen.getByTestId("attach-upload").textContent).toContain("Upload File");
  await user.click(screen.getByTestId("attach-project-files"));
  await user.click(await screen.findByRole("button", { name: /Outputs/ }));
  await user.click(await screen.findByRole("button", { name: /refunds\.csv/ }));
  expect(screen.queryByTestId("pick-sheet")).toBeNull();
  expect(screen.getByTestId("tray-item").textContent).toContain("refunds.csv");
  await user.click(screen.getByRole("button", { name: "Send" }));
  await waitFor(() =>
    expect(c.sentOf("chatSend")).toEqual([
      { project: "p1", text: "", attachments: [{ ref: { case: "path", value: "outputs/refunds.csv" } }] },
    ]),
  );
  expect(screen.queryByTestId("composer-tray")).toBeNull();
});

test("the × on a tile takes it out of the tray", async () => {
  const user = userEvent.setup();
  renderScreen(<ChatScreen project="p1" />, { client: client() });
  uploads.reference("p1", "a.md", 3, "text/markdown");
  await user.click(await screen.findByRole("button", { name: "Remove a.md" }));
  expect(screen.queryByTestId("composer-tray")).toBeNull();
});

test("your message shows its files over the bubble; a picture as a thumbnail", () => {
  const c = client();
  c.chats.set(
    "p1",
    chatView({
      project: "p1",
      loaded: true,
      items: [
        mine(
          [
            { path: "uploads/d/shot.png", size: 2048, mime: "image/png" },
            { path: "outputs/refunds.csv", size: 40, mime: "text/csv" },
          ],
          "use these",
        ),
      ],
    }),
  );
  renderScreen(<ChatScreen project="p1" />, { client: c });
  expect(screen.getByTestId("sent-file").textContent).toContain("refunds.csv");
  expect(screen.getByTestId("sent-image").querySelector("img")?.getAttribute("src")).toBe(
    "/v1/files/p1/thumb?path=uploads%2Fd%2Fshot.png",
  );
  expect(screen.getByTestId("you-message").textContent).toContain("use these");
});

test("the coordinator's files hang under its words as chips that open the viewer", () => {
  const c = client();
  c.chats.set(
    "p1",
    chatView({
      project: "p1",
      loaded: true,
      items: [
        {
          ...mine([{ path: "outputs/plan.md", size: 4, mime: "text/markdown" }], "Plan"),
          author: "coordinator",
        } as Item,
      ],
    }),
  );
  renderScreen(<ChatScreen project="p1" />, { client: c });
  const chip = screen.getByTestId("file-chip");
  expect(chip.textContent).toBe("plan.md");
  expect(screen.queryByTestId("sent-file")).toBeNull();
});
