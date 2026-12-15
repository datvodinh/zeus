import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { useWide } from "../../hooks/useWide.ts";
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

test("from the project it opens the unfinished trees of the computer holding most, with the Trees panel", async () => {
  const c = client();
  page(c);
  await screen.findByTestId("editor-frame");
  expect(c.sentOf("editorOpen")).toEqual([
    { machine: "m1", project: "p1", thread: "", threads: ["t1", "t2"] },
  ]);
  const panel = screen.getByTestId("trees-panel");
  expect(
    within(panel)
      .getAllByTestId("tree")
      .map((t) => t.querySelector("b")?.textContent),
  ).toEqual(["Fix login", "Docs"]);
  expect(within(panel).getByTestId("tree-away").textContent).toContain("On server");
  await userEvent.click(within(panel).getByTestId("show-finished"));
  await waitFor(() => expect(c.sentOf("editorOpen").at(-1)?.threads).toEqual(["t1", "t2", "t3"]));
});

test("a tree on another computer opens the editor there", async () => {
  const c = client();
  page(c);
  await screen.findByTestId("editor-frame");
  await userEvent.click(screen.getByTestId("tree-away"));
  await waitFor(() =>
    expect(c.sentOf("editorOpen").at(-1)).toMatchObject({ machine: "m2", threads: ["t4"] }),
  );
});

test("from a thread it opens that tree with the Thread panel, and says the tree is read-only while the agent works", async () => {
  const c = client(true);
  page(c, "t1");
  await screen.findByTestId("editor-frame");
  expect(c.sentOf("editorOpen")).toEqual([{ machine: "m1", project: "p1", thread: "", threads: ["t1"] }]);
  expect(screen.getByTestId("conv").textContent).toBe("t1");
  expect(screen.getByTestId("editor-state").textContent).toBe(
    "Claude Code is working in “Fix login”: it is read-only until the turn ends.",
  );
  await userEvent.click(screen.getByTestId("toggle-trees"));
  expect(screen.getByTestId("trees-panel")).toBeTruthy();
  expect(screen.queryByTestId("thread-panel")).toBeNull();
});

function Layout() {
  return <p data-testid="layout">{useWide() ? "wide" : "narrow"}</p>;
}

test("the Thread panel is a pane: the thread in it takes its iPhone layout, not its wide one", async () => {
  renderScreen(<EditorPage project="p1" thread="t1" threadPanel={() => <Layout />} />, {
    client: client(),
    wide: true,
  });
  await screen.findByTestId("editor-frame");
  expect(screen.getByTestId("layout").textContent).toBe("narrow");
  expect(screen.getByTestId("thread-panel").classList.contains("mpane")).toBe(true);
});

test("Open in New Tab opens the editor's own address, with no opener", async () => {
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  page(client(), "t2");
  await userEvent.click(await screen.findByTestId("editor-new-tab"));
  expect(open).toHaveBeenCalledWith("https://editor.test/e/x/?workspace=w", "_blank", "noopener,noreferrer");
  expect(screen.getByTestId("editor-state").textContent).toContain("is idle in “Docs”");
  open.mockRestore();
});

test("on a phone the editor stands alone, with no panel", async () => {
  renderScreen(<EditorPage project="p1" thread="t1" threadPanel={() => <p data-testid="conv" />} />, {
    client: client(),
    wide: false,
  });
  await screen.findByTestId("editor-frame");
  expect(screen.queryByTestId("trees-panel")).toBeNull();
  expect(screen.queryByTestId("conv")).toBeNull();
  expect(screen.queryByTestId("toggle-trees")).toBeNull();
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
