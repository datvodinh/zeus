import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, threadView, threadVm } from "../../test/vm.ts";
import { EditorPage } from "./EditorPage.tsx";

const tree = (thread: string, title: string, machine: string, machineName: string, state = "working") => ({
  thread,
  title,
  state,
  active: false,
  machine,
  machineName,
  branch: `thread/${thread}`,
  finished: state === "done" || state === "failed",
});

const box = { id: "m1", name: "dev-box", editor: true, online: true, status: "approved" };
const other = { id: "m2", name: "server", editor: true, online: true, status: "approved" };

function client(busy = false): FakeClient {
  const c = new FakeClient()
    .on("machineList", () => ({ case: "machines", value: { machines: [box, other] } }))
    .on("editorTreesGet", () => ({
      case: "editorTrees",
      value: {
        trees: [
          tree("t1", "Fix login", "m1", "dev-box"),
          tree("t2", "Docs", "m1", "dev-box"),
          tree("t3", "Old work", "m1", "dev-box", "done"),
          tree("t4", "Ops", "m2", "server"),
        ],
      },
    }))
    .on("editorOpen", () => ({
      case: "editorSession",
      value: { id: "ed1", url: "https://editor.test/e/x/?workspace=w", workspace: true },
    }));
  c.chats.set(
    "p1",
    chatView({
      threads: [
        threadVm({ id: "t1", title: "Fix login", state: "working", active: busy, harness: "claude-code" }),
        threadVm({ id: "t2", title: "Docs", state: "working" }),
        threadVm({ id: "t3", title: "Old work", state: "done" }),
        threadVm({ id: "t4", title: "Ops", state: "working" }),
      ],
    }),
  );
  return c;
}

const page = (c: FakeClient, thread?: string) =>
  renderScreen(
    <EditorPage project="p1" thread={thread} threadPanel={(id) => <p data-testid="conv">{id}</p>} />,
    {
      client: c,
      wide: true,
    },
  );

test("a tree on another computer opens the editor there", async () => {
  const c = client();
  page(c);
  await screen.findByTestId("editor-frame");
  await userEvent.click(screen.getByTestId("tree-away"));
  await waitFor(() =>
    expect(c.sentOf("editorOpen").at(-1)).toMatchObject({ machine: "m2", threads: ["t4"] }),
  );
});

const oldHost =
  "The computer that holds this project runs an older daemon, so it cannot list the agents' trees. Update its daemon to see them.";

test("when the project's computer cannot list the trees, it says so and offers the project's folder", async () => {
  const c = client().fail("editorTreesGet", "unavailable", oldHost, "old_daemon");
  page(c);
  expect((await screen.findByTestId("editor-old-host")).textContent).toBe(oldHost);
  expect(screen.queryByText("Looking for the agents' trees…")).toBeNull();
  expect(c.sentOf("editorOpen")).toEqual([]);
  await userEvent.click(screen.getByTestId("editor-folder"));
  await screen.findByTestId("editor-frame");
  expect(c.sentOf("editorOpen")).toEqual([{ machine: "m1", project: "p1", thread: "", threads: [] }]);
});

test("when the project's computer cannot list the trees, a thread's editor opens on its latest run's computer", async () => {
  const c = client().fail("editorTreesGet", "unavailable", oldHost, "old_daemon");
  c.threads.set("t4", threadView({ runs: [{ machine: "m2" } as never] }));
  page(c, "t4");
  await screen.findByTestId("editor-frame");
  expect(c.sentOf("editorOpen")).toEqual([{ machine: "m2", project: "p1", thread: "", threads: ["t4"] }]);
  expect(screen.getByTestId("editor-old-host").textContent).toBe(oldHost);
});
