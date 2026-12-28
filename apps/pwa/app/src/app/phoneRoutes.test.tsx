import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { AuthContext } from "../hooks/useAuth.ts";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { artifactVm, chatView, desktopVm, fleetView, machineVm, threadView, threadVm } from "../test/vm.ts";
import { phoneRoute } from "./phoneRoutes.tsx";

const session = {
  auth: {
    setup: false,
    signedIn: true,
    name: "Sam",
    providers: { email: true, github: false, apple: false },
  },
  refresh: () => Promise.resolve(),
};

function show(path: string) {
  history.replaceState(null, "", path);
  const client = new FakeClient();
  client.threads.set("t1", threadView({ thread: threadVm() }));
  client.chats.set("p1", chatView({ project: "p1", artifacts: [artifactVm({ name: "q4-plan" })] }));
  client.fleet = fleetView({ machines: [machineVm()], desktops: [desktopVm()] });
  const page = phoneRoute(path, () => {});
  render(<AuthContext.Provider value={session}>{page}</AuthContext.Provider>, {
    wrapper: wrapper({ client }).Wrap,
  });
}

test.each([
  ["/", "projects"],
  ["/nowhere", "projects"],
  ["/search", "project-search"],
  ["/archived", "archived"],
  ["/inbox", "inbox"],
  ["/schedules", "agenda-page"],
  ["/machines", "machines-page"],
  ["/machines/agents", "machines-page"],
  ["/machines/agents/codex", "agent-detail"],
  ["/machines/connections", "machines-page"],
  ["/machines/m1/desktops/d1", "desktop-page"],
  ["/settings", "settings-phone"],
  ["/settings/approvals", "settings-approvals"],
  ["/p/p1", "chat-drop"],
  ["/p/p1/threads", "overview"],
  ["/p/p1/threads/new", "new-thread-page"],
  ["/p/p1/files/all", "overview"],
  ["/p/p1/files/all/docs", "files-page"],
  ["/p/p1/file/notes%2Fplan.md", "file-viewer"],
  ["/p/p1/artifacts/q4-plan", "artifact-viewer"],
  ["/p/p1/settings", "project-settings"],
  ["/p/p1/settings/machines", "project-machine-list"],
  ["/p/p1/pr/acme/site/7", "change"],
  ["/t/t1", "thread-page"],
])("%s is the page %s", async (path, testId) => {
  show(path);
  expect(await screen.findByTestId(testId)).toBeTruthy();
});

test.each(["threads", "files", "schedules"])("a project's %s have an address of their own", (tab) => {
  show(`/p/p1/${tab}`);
  expect(screen.getByTestId(`overview-${tab}`).getAttribute("aria-selected")).toBe("true");
});

test("search starts in its field", () => {
  show("/search");
  expect(document.activeElement).toBe(screen.getByRole("searchbox"));
});
