import { renderHook } from "@testing-library/react";
import { isValidElement, type ReactNode } from "react";
import { describe, expect, test } from "vitest";
import { navigate } from "../../lib/router.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { type MacPlace, useMacRoute } from "./routes.tsx";

const slot = (n: ReactNode) => {
  if (!isValidElement(n)) return n ?? undefined;
  return [(n.type as { name: string }).name, n.props as Record<string, unknown>];
};

const shape = ({ main, pane, over, ...rest }: MacPlace) => ({
  ...rest,
  main: slot(main),
  pane: slot(pane),
  over: slot(over),
});

function route(path: string, fallback?: string, client = new FakeClient()) {
  const { Wrap } = wrapper({ client });
  return renderHook(() => shape(useMacRoute(path, fallback)), { wrapper: Wrap }).result.current;
}
const chatOf = (project: string) => ["ChatScreen", { project }];

function threadIn(project: string) {
  const client = new FakeClient();
  client.threads.set("t1", threadView({ thread: threadVm({ project }) }));
  return client;
}

describe("useMacRoute", () => {
  test.each([
    ["/p/p1/threads", ["Overview", { project: "p1", tab: "threads" }]],
    ["/p/p1/files", ["Overview", { project: "p1", tab: "files" }]],
    ["/p/p1/schedules", ["Overview", { project: "p1", tab: "schedules" }]],
    ["/p/p1/files/all", ["Overview", { project: "p1", tab: "files" }]],
    ["/p/p1/files/all/docs%2Fold", ["FolderScreen", { project: "p1", dir: "docs/old" }]],
    ["/p/p1/schedules/s1", ["SchedulesScreen", { project: "p1", id: "s1" }]],
    ["/p/p1/schedules/s1/runs/r2", ["SchedulesScreen", { project: "p1", id: "s1", run: "r2" }]],
    ["/p/p1/coordinator", ["CoordinatorScreen", { project: "p1" }]],
    ["/p/p1/threads/new", ["NewThreadPage", { project: "p1" }]],
  ])("%s stands beside the project's chat", (path, pane) => {
    expect(route(path)).toEqual({
      main: chatOf("p1"),
      pane,
      project: "p1",
      chat: true,
      home: "/p/p1",
    });
  });

  test.each([
    ["/p/p1/file/notes%2Fplan.md", ["FilePage", { project: "p1", path: "notes/plan.md" }]],
    ["/p/p1/artifacts/q4-plan", ["ArtifactScreen", { project: "p1", name: "q4-plan" }]],
  ])("%s takes the wide inspector, and with /full the whole main column", (path, page) => {
    expect(route(path)).toMatchObject({ main: chatOf("p1"), pane: page, wide: true, chat: true });
    expect(route(`${path}/full`)).toEqual({ main: page, project: "p1", focus: true });
  });

  test("a thread and its changes stand beside the chat of the project it is in", () => {
    expect(route("/t/t1", "p9", threadIn("p2"))).toMatchObject({
      main: chatOf("p2"),
      pane: ["ThreadScreen", { id: "t1" }],
      project: "p2",
      home: "/p/p2",
    });
    const place = { base: "/t/t1", target: { kind: "work", thread: "t1" } };
    expect(route("/t/t1/changes", "p9", threadIn("p2"))).toMatchObject({
      main: chatOf("p2"),
      pane: ["ChangePage", { place }],
      wide: true,
    });
  });

  test.each([
    ["/p/p1/pr/acme/site/7/files/src%2Fa.ts", "src/a.ts"],
    ["/t/t1/changes/files/a.ts", "a.ts"],
  ])("%s is the change alone in the main column", (path, file) => {
    expect(route(path, "p9", threadIn("p1"))).toMatchObject({
      main: ["ChangePage", { path: file }],
      pane: undefined,
      project: "p1",
      focus: true,
    });
  });

  test.each([
    ["/machines/m1/desktops/run%3Ar1", ["ScreenPage", { machine: "m1", id: "run:r1", control: false }]],
    [
      "/machines/m1/desktops/host%3Am1/control",
      ["ScreenPage", { machine: "m1", id: "host:m1", control: true }],
    ],
    ["/machines/m1/remote", ["RemotePage", { machine: "m1" }]],
    ["/machines/m1/editor", ["MachineEditorScreen", { id: "m1" }]],
  ])("%s takes the main column alone and keeps the last project", (path, main) => {
    expect(route(path, "p9")).toEqual({ main, project: "p9", focus: true });
  });

  test.each([
    ["/inbox", "InboxScreen", {}],
    ["/inbox/a1", "InboxScreen", { id: "a1" }],
    ["/archived", "ArchivedScreen", {}],
  ])("%s has no inspector", (path, name, props) => {
    const r = route(path, "p9");
    expect(r.main).toEqual([name, expect.objectContaining(props)]);
    expect(r).toMatchObject({ project: "p9", pane: undefined });
    expect(r.home).toBeUndefined();
  });

  test.each([
    ["/schedules", "AgendaScreen", undefined, "/schedules"],
    [
      "/schedules/p1/s1",
      "AgendaScreen",
      ["SchedulesScreen", { project: "p1", id: "s1", agenda: true }],
      "/schedules",
    ],
    ["/machines", "MachinesPage", undefined, "/machines"],
    ["/machines/m1", "MachinesPage", ["MachineScreen", expect.objectContaining({ id: "m1" })], "/machines"],
    ["/machines/agents/codex", "MachinesPage", ["AgentScreen", { id: "codex" }], "/machines/agents"],
    [
      "/machines/connections/npm",
      "MachinesPage",
      ["ConnectionScreen", { name: "npm" }],
      "/machines/connections",
    ],
  ])("%s: the list, and what you picked in the inspector", (path, main, pane, home) => {
    const r = route(path, "p9");
    expect((r.main as [string])[0]).toBe(main);
    expect(r).toMatchObject({ pane, project: "p9", home });
  });

  test("Settings opens over the page you came from, else over the last project's chat", () => {
    const over = ["SettingsScreen", { tab: "backup" }];
    expect(route("/settings/backup", "p9")).toMatchObject({ main: chatOf("p9"), over });
    navigate("/machines/m1");
    navigate("/settings/backup");
    const r = route("/settings/backup", "p9");
    expect((r.main as [string])[0]).toBe("MachinesPage");
    expect(r).toMatchObject({ pane: ["MachineScreen", expect.objectContaining({ id: "m1" })], over });
  });

  test("an address that is no page is the last project's chat, or nothing without one", () => {
    expect(route("/nowhere", "p9")).toMatchObject({ main: chatOf("p9"), chat: true });
    expect(route("/")).toEqual({});
  });
});
