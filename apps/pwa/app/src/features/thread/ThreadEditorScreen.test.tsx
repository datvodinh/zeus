import type { RunVm, ThreadView } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, threadView, threadVm } from "../../test/vm.ts";
import { ThreadEditorScreen } from "./ThreadEditorScreen.tsx";
import { ThreadScreen } from "./ThreadScreen.tsx";

const run = (over: Partial<RunVm> = {}): RunVm => ({
  id: "r1",
  machine: "m1",
  machineName: "linux-02",
  state: "running",
  harness: "claude-code",
  model: "",
  startedMs: 0,
  endedMs: 0,
  ...over,
});

const box = { id: "m1", name: "linux-02", editor: true, online: true, status: "approved" };

function client(tv: Partial<ThreadView> = {}, machines: object[] = [box]): FakeClient {
  const c = new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: { inbound: "ask" } }))
    .on("machineList", () => ({ case: "machines", value: { machines } }))
    .on("editorOpen", () => ({ case: "editorSession", value: { url: "https://ed-1.editor.test/?tkn=abc" } }));
  const thread = tv.thread ?? threadVm({ project: "p1", title: "Fix checkout", harness: "claude-code" });
  c.threads.set("t1", threadView({ runs: [run()], ...tv, thread }));
  c.chats.set("p1", chatView({ threads: [thread] }));
  return c;
}

const menuItems = async () => {
  await userEvent.click(screen.getByTestId("thread-more"));
  return screen.getAllByRole("menuitem").map((m) => m.textContent);
};

test("the thread's menu opens VS Code on the worker its run is on, in the thread's folder", async () => {
  renderScreen(<ThreadScreen id="t1" />, { client: client(), wide: true });
  await waitFor(async () => expect(await menuItems()).toContain("Open VS Code"));
  await userEvent.click(screen.getByTestId("thread-editor"));
  expect(location.pathname).toBe("/t/t1/editor");
});

test.each([
  ["a worker with no editor", { ...box, editor: false }],
  ["a worker that is off", { ...box, online: false }],
  ["a worker not approved", { ...box, status: "pending" }],
])("the menu offers no VS Code on %s", async (_, m) => {
  const c = client({}, [m]);
  renderScreen(<ThreadScreen id="t1" />, { client: c, wide: true });
  await waitFor(() => expect(c.sentOf("machineList")).toHaveLength(1));
  expect(await menuItems()).not.toContain("Open VS Code");
});

test("a thread that never ran offers no VS Code", async () => {
  const c = client({ runs: [] });
  renderScreen(<ThreadScreen id="t1" />, { client: c, wide: true });
  expect(await menuItems()).not.toContain("Open VS Code");
  expect(c.sentOf("machineList")).toHaveLength(0);
});

test("in the pane beside the chat, where a wide window shows a thread, the menu offers VS Code", async () => {
  renderScreen(<ThreadScreen id="t1" />, { client: client(), wide: true, place: "pane" });
  await waitFor(async () => expect(await menuItems()).toContain("Open VS Code"));
});

test("a phone-wide window offers no VS Code", async () => {
  renderScreen(<ThreadScreen id="t1" />, { client: client(), wide: false });
  expect(await menuItems()).not.toContain("Open VS Code");
});

test("the editor page opens the thread's folder on its worker, and names the agent editing there", async () => {
  const c = client({
    thread: threadVm({ project: "p1", title: "Fix checkout", state: "working", active: true }),
  });
  renderScreen(<ThreadEditorScreen id="t1" />, { client: c, wide: true });
  expect(screen.getByTestId("title").textContent).toBe("Fix checkout");
  expect(await screen.findByText("VS Code on linux-02")).toBeTruthy();
  expect(screen.getByTestId("editor-agent").textContent).toBe("Claude Code is editing here");
  await screen.findByTestId("editor-frame");
  expect(c.sentOf("editorOpen")).toEqual([{ machine: "m1", project: "p1", thread: "t1" }]);
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/t/t1");
});

test("while the thread is not running, the agent is named as the one that edits there when it runs", async () => {
  const c = client({
    thread: threadVm({ project: "p1", title: "Fix checkout", state: "review_ready" }),
    runs: [run({ harness: "codex", state: "done" })],
  });
  renderScreen(<ThreadEditorScreen id="t1" />, { client: c, wide: true });
  await screen.findByTestId("editor-frame");
  expect(screen.getByTestId("editor-agent").textContent).toBe("Codex edits here when the thread runs");
});
