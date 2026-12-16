import { renderHook, waitFor } from "@testing-library/react";
import { isValidElement, type ReactNode } from "react";
import { describe, expect, test } from "vitest";
import { navigate } from "../../lib/router.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { type MacPlace, movedTo, useMacRoute } from "./routes.tsx";

describe("movedTo", () => {
  test.each([
    ["/workers", "/machines"],
    ["/workers/m1", "/machines/m1"],
    ["/workers/m1/editor", "/machines/m1/editor"],
    ["/connections", "/machines/connections"],
    ["/connections/NPM_TOKEN", "/machines/connections/NPM_TOKEN"],
    ["/credentials", "/machines/connections"],
    ["/credentials/k", "/machines/connections/k"],
    ["/credentials/connection:stripe", "/machines/connections/stripe"],
    ["/machines/credentials", "/machines/connections"],
    ["/machines/credentials/connection%3Astripe", "/machines/connections/stripe"],
    ["/settings/agents", "/machines/agents"],
    ["/settings/agents/a1", "/machines/agents/a1"],
  ])("the old address %s is now %s", (old, now) => {
    expect(movedTo(old)).toBe(now);
  });

  test.each(["/", "/machines", "/workersx", "/connectionsx", "/settings", "/settings/agentsx", "/p/workers"])(
    "%s has not moved",
    (path) => {
      expect(movedTo(path)).toBeUndefined();
    },
  );
});

const slot = (n: ReactNode) => {
  if (!isValidElement(n)) return n === null ? null : undefined;
  const { place: _, ...props } = n.props as Record<string, unknown>;
  return [(n.type as { name: string }).name, props];
};

/** What the route puts where: each slot's component and the props that came from the address. */
function shape(r: MacPlace) {
  return {
    main: slot(r.main),
    pane: slot(r.pane),
    over: slot(r.over),
    project: r.project,
    chat: r.chat,
    focus: r.focus,
  };
}

function route(path: string, fallback?: string, client = new FakeClient()) {
  const { Wrap } = wrapper({ client });
  return renderHook(() => shape(useMacRoute(path, fallback)), { wrapper: Wrap });
}
const chatOf = (project: string) => ["ChatScreen", { project }];
const none = {
  main: undefined,
  pane: undefined,
  over: undefined,
  project: undefined,
  chat: undefined,
  focus: undefined,
};

describe("useMacRoute", () => {
  test("a project is its chat in the main column with no pane", () => {
    expect(route("/p/p1").result.current).toEqual({ ...none, main: chatOf("p1"), project: "p1", chat: true });
  });

  test.each([
    ["/p/p1/threads", "threads"],
    ["/p/p1/files", "files"],
    ["/p/p1/library", "outputs"],
    ["/p/p1/outputs", "outputs"],
    ["/p/p1/schedules", "schedules"],
  ])("%s is the chat with the Overview's %s tab in the pane", (path, tab) => {
    expect(route(path).result.current).toEqual({
      ...none,
      main: chatOf("p1"),
      pane: ["Overview", { project: "p1", tab }],
      project: "p1",
      chat: true,
    });
  });

  test.each([
    ["/p/p1/schedules/s1", ["SchedulesScreen", { project: "p1", id: "s1" }]],
    ["/p/p1/schedules/s1/runs/r2", ["SchedulesScreen", { project: "p1", id: "s1", run: "r2" }]],
    ["/p/p1/coordinator", ["CoordinatorScreen", { project: "p1" }]],
    ["/p/p1/threads/new", ["NewThreadPage", { project: "p1" }]],
    ["/p/p1/artifacts", ["ArtifactsScreen", { project: "p1" }]],
    ["/p/p1/artifacts/q4-plan", ["ArtifactScreen", { project: "p1", name: "q4-plan" }]],
  ])("%s opens in the pane beside the chat", (path, pane) => {
    expect(route(path).result.current).toMatchObject({ main: chatOf("p1"), pane, chat: true });
  });

  test("a thread opens alone until it says its project, then beside that project's chat", async () => {
    const client = new FakeClient();
    const { result } = route("/t/t1", "p9", client);
    expect(result.current).toEqual({ ...none, main: null, pane: ["ThreadScreen", { id: "t1" }] });
    expect([...client.watched.keys()]).toEqual(["thread:t1"]);
    client.threads.set("t1", threadView({ thread: threadVm({ project: "p2" }) }));
    client.emit("thread:t1");
    await waitFor(() => expect(result.current.main).toEqual(chatOf("p2")));
    expect(result.current).toMatchObject({ pane: ["ThreadScreen", { id: "t1" }], project: "p2", chat: true });
  });

  test("a thread's VS Code is the editor page on its tree, full width, with the thread's project kept", () => {
    const client = new FakeClient();
    client.threads.set("t1", threadView({ thread: threadVm({ project: "p2" }) }));
    expect(route("/t/t1/editor", "p9", client).result.current).toMatchObject({
      main: ["EditorPage", { project: "p2", thread: "t1" }],
      pane: undefined,
      project: "p2",
      focus: true,
    });
  });

  test("a project's VS Code is the editor page on its trees, full width", () => {
    expect(route("/p/p1/editor").result.current).toMatchObject({
      main: ["EditorPage", { project: "p1", thread: undefined }],
      project: "p1",
      focus: true,
    });
  });

  test("a pull request opened from a chat is a pane beside it", () => {
    expect(route("/p/p1/pr/acme/site/7").result.current).toMatchObject({
      main: chatOf("p1"),
      pane: ["ChangePage", { pane: true }],
      project: "p1",
      chat: true,
    });
  });

  test("a thread's changes are a pane beside its project's chat", () => {
    const client = new FakeClient();
    client.threads.set("t1", threadView({ thread: threadVm({ project: "p2" }) }));
    expect(route("/t/t1/changes", undefined, client).result.current).toMatchObject({
      main: chatOf("p2"),
      pane: ["ChangePage", { pane: true }],
      project: "p2",
    });
  });

  test.each([
    ["/p/p1/pr/acme/site/7/files", undefined, "p1"],
    ["/p/p1/pr/acme/site/7/files/src%2Fa.ts", "src/a.ts", "p1"],
    ["/t/t1/changes/files/a.ts", "a.ts", ""],
  ])("%s is the wide diff in the main column, with no chat", (path, file, project) => {
    expect(route(path).result.current).toEqual({ ...none, main: ["DiffWindow", { path: file }], project });
  });

  test.each([
    ["/machines/m1/desktops/run%3Ar1", ["DesktopPage", { machine: "m1", id: "run:r1" }]],
    ["/machines/m1/desktops/host%3Am1/control", ["ControlPage", { machine: "m1", desktop: "host:m1" }]],
    ["/inbox", ["InboxScreen", {}]],
    ["/inbox/a1", ["InboxScreen", { id: "a1" }]],
    ["/schedules", ["AgendaScreen", {}]],
    ["/machines/m1/editor", ["MachineEditorScreen", { id: "m1" }]],
    ["/machines", ["MachinesPage", { path: "/machines" }]],
    ["/machines/agents/a1", ["MachinesPage", { path: "/machines/agents/a1" }]],
  ])("%s takes the main column and keeps the last project", (path, main) => {
    expect(route(path, "p9").result.current).toEqual({ ...none, main, project: "p9" });
  });

  test.each([
    ["/settings", {}],
    ["/settings/usage", { tab: "usage" }],
    ["/settings/rules/r1", { tab: "rules", id: "r1" }],
  ])("%s opens Settings over the last project's chat", (path, props) => {
    expect(route(path, "p9").result.current).toEqual({
      ...none,
      main: chatOf("p9"),
      over: ["SettingsScreen", props],
      project: "p9",
      chat: true,
    });
  });

  test("/library is the last project's Overview on Outputs, or nothing without a project", () => {
    expect(route("/library", "p9").result.current).toEqual({
      ...none,
      main: chatOf("p9"),
      pane: ["Overview", { project: "p9", tab: "outputs" }],
      project: "p9",
      chat: true,
    });
    expect(route("/library").result.current).toEqual(none);
  });

  test("Settings opened from a page opens over that page, not the last chat", () => {
    navigate("/machines/m1");
    navigate("/settings/usage");
    expect(route("/settings/usage", "p9").result.current).toEqual({
      ...none,
      main: ["MachinesPage", { path: "/machines/m1" }],
      over: ["SettingsScreen", { tab: "usage" }],
      project: "p9",
    });
    navigate("/", true);
  });

  test("Settings with no project at all opens over nothing", () => {
    expect(route("/settings").result.current).toEqual({ ...none, over: ["SettingsScreen", {}] });
  });

  test("an address that is no page is the last project's chat, or nothing without one", () => {
    expect(route("/nowhere", "p9").result.current).toMatchObject({ main: chatOf("p9"), chat: true });
    expect(route("/").result.current).toEqual(none);
  });
});
