import type { Item } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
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
  renderScreen(<ChatScreen project="p1" />, { client: c });
  await user.click(screen.getByTestId("composer-plus"));
  expect(screen.getByTestId("attach-upload").textContent).toBe("Upload a File");
  await user.click(screen.getByTestId("attach-project-files"));
  await user.click(await screen.findByTestId("file-folder"));
  await user.click(await screen.findByTestId("file-row"));
  expect(screen.queryByTestId("pick-sheet")).toBeNull();
  expect(screen.getByTestId("tray-item").textContent).toContain("refunds.csv");
  await user.click(screen.getByRole("button", { name: "Send" }));
  await waitFor(() =>
    expect(c.sentOf("chatSend")).toMatchObject([
      { project: "p1", text: "", attachments: [{ ref: { case: "path", value: "outputs/refunds.csv" } }] },
    ]),
  );
  expect(screen.queryByTestId("composer-tray")).toBeNull();
});

test("the coordinator's files hang under its words, each with its name, and open the file", async () => {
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
  const card = screen.getByTestId("file-chip");
  expect(card.querySelector(".t-strong")?.textContent).toBe("plan.md");
  expect(card.querySelector("img")).toBeNull();
  expect(screen.queryByTestId("sent-file")).toBeNull();
  await userEvent.click(card);
  expect(location.pathname).toBe("/p/p1/file/outputs%2Fplan.md");
});
