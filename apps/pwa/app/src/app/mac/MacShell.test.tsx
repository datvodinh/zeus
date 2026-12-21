import { signOut } from "@app/client";
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { closeProjectSettings, projectSettingsOpen } from "../../lib/projectSettings.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { chatView, threadVm } from "../../test/vm.ts";
import { MacShell } from "./MacShell.tsx";
import { paneOpen, setPaneOpen } from "./pane.ts";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  signOut: vi.fn(() => Promise.resolve()),
}));

beforeEach(() => {
  sessionStorage.clear();
  vi.mocked(signOut).mockClear();
});

const session = {
  auth: {
    setup: true,
    signedIn: true,
    name: "",
    email: "sam@example.com",
    providers: { email: true, github: false, apple: false },
  },
  refresh: () => Promise.resolve(),
};

/** The shell at the address in the bar, following it as the app's router does. */
function AtPath({ onNewProject }: { onNewProject: () => void }) {
  return <MacShell path={usePath()} onNewProject={onNewProject} />;
}

type P = Parameters<typeof project>[0];
function show(path: string, opts: { projects?: P[]; archived?: P[]; client?: FakeClient } = {}) {
  history.replaceState(null, "", path);
  const client = opts.client ?? new FakeClient();
  const onNewProject = vi.fn();
  renderScreen(
    <AuthContext.Provider value={session}>
      <AtPath onNewProject={onNewProject} />
    </AuthContext.Provider>,
    {
      client,
      wide: true,
      projects: (
        opts.projects ?? [
          { id: "p1", name: "Site" },
          { id: "p2", name: "Billing" },
        ]
      ).map((p) => project(p)),
      archived: (opts.archived ?? []).map((p) => project(p)),
    },
  );
  return { client, onNewProject };
}
const win = () => screen.getByTestId("mac-window");

describe("the window", () => {
  test("with no project at all, the main column welcomes and offers New Project", async () => {
    const { onNewProject } = show("/", { projects: [] });
    expect(screen.getByTestId("first-run").textContent).toContain("Welcome to Product");
    await userEvent.click(screen.getByTestId("first-new-project"));
    expect(onNewProject).toHaveBeenCalledTimes(1);
    expect(screen.queryByTestId("pane")).toBeNull();
  });

  test("a project's chat has no pane; its threads open one, and the choice is remembered", async () => {
    show("/p/p2");
    expect(screen.queryByTestId("pane")).toBeNull();
    expect(win().getAttribute("data-pane")).toBeNull();
    expect(localStorage.getItem("lastProject")).toBe("p2");
    expect(paneOpen()).toBe(false);
    await userEvent.click(screen.getByTestId("open-threads"));
    expect(location.pathname).toBe("/p/p2/threads");
    expect(await screen.findByTestId("overview")).toBeTruthy();
    expect(win().getAttribute("data-pane")).toBe("open");
    await waitFor(() => expect(paneOpen()).toBe(true));
  });

  test("Getting Started is a card under the welcome, never a section of the sidebar", async () => {
    show("/", { projects: [] });
    const card = await within(screen.getByTestId("first-run")).findByTestId("getting-started");
    expect(card.textContent).toContain("Getting Started");
    expect(within(screen.getByTestId("sidebar")).queryByTestId("getting-started")).toBeNull();
  });

  test("it is named after the open project, and after the app with none open", () => {
    document.title = "Product";
    show("/p/p2");
    expect(document.title).toBe("Billing");
    act(() => navigate("/inbox"));
    expect(document.title).toBe("Product");
  });

  test("a lost connection says Reconnecting until it is back", async () => {
    const { client } = show("/inbox");
    expect(screen.queryByTestId("offline")).toBeNull();
    client.setConnection("offline");
    expect((await screen.findByTestId("offline")).textContent).toBe("Reconnecting…");
    client.setConnection("open");
    await waitFor(() => expect(screen.queryByTestId("offline")).toBeNull());
  });
});

describe("search", () => {
  test("Command K and Control K open the palette anywhere and close it again", () => {
    show("/inbox");
    expect(screen.queryByTestId("palette")).toBeNull();
    fireEvent.keyDown(window, { key: "k", metaKey: true });
    expect(screen.getByTestId("palette")).toBeTruthy();
    fireEvent.keyDown(window, { key: "K", ctrlKey: true });
    expect(screen.queryByTestId("palette")).toBeNull();
    fireEvent.keyDown(window, { key: "k" });
    expect(screen.queryByTestId("palette")).toBeNull();
  });

  test("the sidebar's search field opens it; Escape closes it and stays on the page", async () => {
    show("/inbox");
    await userEvent.click(screen.getByTestId("side-search"));
    expect(screen.getByTestId("palette")).toBeTruthy();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByTestId("palette")).toBeNull();
    expect(location.pathname).toBe("/inbox");
  });

  test("the /search address opens the palette, and closing it goes back to the last project", async () => {
    localStorage.setItem("lastProject", "p2");
    show("/search");
    expect(await screen.findByTestId("palette")).toBeTruthy();
    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => expect(location.pathname).toBe("/p/p2"));
  });
});

describe("the sidebar", () => {
  test("the rows go to their pages and mark the one that is open", async () => {
    show("/machines/agents");
    expect(screen.getByTestId("side-machines").getAttribute("aria-current")).toBe("page");
    expect(screen.getByTestId("side-inbox").getAttribute("aria-current")).toBeNull();
    await userEvent.click(screen.getByTestId("side-schedules"));
    expect(location.pathname).toBe("/schedules");
    await waitFor(() =>
      expect(screen.getByTestId("side-schedules").getAttribute("aria-current")).toBe("page"),
    );
    await userEvent.click(screen.getByTestId("side-inbox"));
    expect(location.pathname).toBe("/inbox");
  });

  test("a project row shows its last message with who said it, and its counts", () => {
    show("/p/p1", {
      projects: [
        {
          id: "p1",
          name: "Site",
          lastMessage: { from: "user", text: "ship it", atMs: 1n },
          unread: 3,
          activeThreads: 1,
        },
        {
          id: "p2",
          name: "Billing",
          lastMessage: { from: "thread", threadTitle: "Totals", text: "which tax?", atMs: 1n },
          openQuestions: 2,
          unread: 9,
        },
        {
          id: "p3",
          name: "Docs",
          lastMessage: { from: "thread", threadTitle: "Typos", text: "done", atMs: 1n },
        },
        { id: "p4", name: "New", repository: "acme/new" },
        { id: "p5", name: "Bot", lastMessage: { from: "coordinator", text: "hello", atMs: 1n } },
      ],
    });
    const rows = screen.getAllByTestId("project-row");
    const preview = (i: number) => rows[i]?.querySelector(".pv")?.textContent;
    expect(preview(0)).toBe("You: ship it");
    expect(within(rows[0] as HTMLElement).getByTestId("unread-count").textContent).toBe("3");
    expect(within(rows[0] as HTMLElement).getByTestId("working-dot")).toBeTruthy();
    expect(rows[0]?.getAttribute("aria-current")).toBe("page");
    expect(preview(1)).toBe("Totals asks: which tax?");
    expect(within(rows[1] as HTMLElement).getByTestId("question-count").textContent).toBe("2");
    expect(within(rows[1] as HTMLElement).queryByTestId("working-dot")).toBeNull();
    expect(preview(2)).toBe("Typos: done");
    expect(rows[2]?.querySelector(".badge")).toBeNull();
    expect(preview(3)).toBe("acme/new");
    expect(preview(4)).toBe("hello");
  });

  test("with the pane left open, a project row opens the project with its threads", async () => {
    setPaneOpen(true);
    show("/inbox");
    expect(screen.getAllByTestId("project-row")[1]?.getAttribute("href")).toBe("/p/p2/threads");
    await userEvent.click(screen.getAllByTestId("project-row")[1] as HTMLElement);
    expect(location.pathname).toBe("/p/p2/threads");
  });

  test("the account shows who is signed in and opens a menu with Settings and Sign Out", async () => {
    const assign = vi.fn();
    show("/inbox");
    const account = screen.getByTestId("side-account");
    expect(account.textContent).toBe("Ssam@example.com");
    expect(account.getAttribute("aria-expanded")).toBe("false");
    await userEvent.click(account);
    expect(account.getAttribute("aria-expanded")).toBe("true");
    await userEvent.click(screen.getByTestId("side-settings"));
    expect(location.pathname).toBe("/settings");
    expect(screen.queryByTestId("account-menu-list")).toBeNull();
    await userEvent.click(account);
    fireEvent.mouseDown(document.body);
    expect(screen.queryByTestId("account-menu-list")).toBeNull();
    await userEvent.click(account);
    vi.stubGlobal("location", { assign, pathname: "/settings", search: "" });
    await userEvent.click(screen.getByTestId("side-sign-out"));
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/"));
    expect(signOut).toHaveBeenCalledTimes(1);
  });
});

describe("the Overview pane", () => {
  test("its tabs go to the project's threads, files and schedules", async () => {
    show("/p/p1/threads");
    const tabs = within(screen.getByTestId("overview"));
    expect(tabs.getByTestId("overview-threads").getAttribute("aria-selected")).toBe("true");
    expect(tabs.queryByTestId("new-schedule")).toBeNull();
    await userEvent.click(tabs.getByTestId("overview-schedules"));
    expect(location.pathname).toBe("/p/p1/schedules");
    await waitFor(() =>
      expect(screen.getByTestId("overview-schedules").getAttribute("aria-selected")).toBe("true"),
    );
    expect(screen.getByTestId("new-schedule")).toBeTruthy();
    await userEvent.click(screen.getByTestId("overview-files"));
    expect(location.pathname).toBe("/p/p1/files");
  });

  test("the plus follows the tab: New thread on Threads opens the empty thread page beside the chat", async () => {
    show("/p/p1/threads");
    expect(screen.queryByTestId("new-schedule")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "New thread" }));
    expect(location.pathname).toBe("/p/p1/threads/new");
    await waitFor(() => expect(screen.getByTestId("new-thread-page")).toBeTruthy());
    expect(within(screen.getByTestId("pane")).getByTestId("thread-capsule").textContent).toBe("New thread");
    expect(within(screen.getByTestId("main")).getByTestId("chat-feed")).toBeTruthy();
  });

  test("the threads button closes the pane, and carries a dot while a thread needs you", async () => {
    const client = new FakeClient();
    client.chats.set("p1", chatView({ threads: [threadVm({ state: "needs_you" })] }));
    show("/p/p1/threads", { client });
    const buttons = screen.getAllByTestId("open-threads");
    expect(buttons.every((b) => b.getAttribute("aria-pressed") === "true")).toBe(true);
    expect(buttons[0]?.getAttribute("aria-label")).toBe("Threads, one asks");
    await userEvent.click(buttons[0] as HTMLElement);
    expect(location.pathname).toBe("/p/p1");
  });
});

describe("the Machines page", () => {
  test("its tabs are Machines, Agents and Connections, each at its own address", async () => {
    show("/machines");
    const page = within(screen.getByTestId("machines-page"));
    expect(page.getByTestId("machines-tab-machines").getAttribute("aria-selected")).toBe("true");
    expect(page.getByTestId("add-machine").getAttribute("aria-label")).toBe("Add a Machine");
    await userEvent.click(page.getByTestId("machines-tab-agents"));
    expect(location.pathname).toBe("/machines/agents");
    await waitFor(() =>
      expect(screen.getByTestId("machines-tab-agents").getAttribute("aria-selected")).toBe("true"),
    );
    expect(screen.queryByTestId("add-machine")).toBeNull();
    expect(screen.queryByTestId("add-connection")).toBeNull();
    await userEvent.click(screen.getByTestId("machines-tab-connections"));
    expect(location.pathname).toBe("/machines/connections");
    expect((await screen.findByTestId("add-connection")).getAttribute("aria-label")).toBe("Add Connection");
    await userEvent.click(screen.getByTestId("machines-tab-machines"));
    expect(location.pathname).toBe("/machines");
  });
});

const paneW = () => screen.getByTestId("mac-window").style.getPropertyValue("--pane-w");
function dragEdge(from: number, to: number) {
  const edge = screen.getByTestId("pane-edge");
  fireEvent.pointerDown(edge, { clientX: from, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: to, pointerId: 1 });
  return edge;
}

describe("the pane's width", () => {
  beforeEach(() => {
    Element.prototype.setPointerCapture = vi.fn();
    window.innerWidth = 1440;
  });

  test("dragging its edge resizes it as you go, and the width is kept for the next window", () => {
    show("/p/p1/threads");
    const edge = dragEdge(1040, 890);
    expect(paneW()).toBe("550px");
    expect(screen.getByTestId("mac-window").dataset.resizing).toBe("pane");
    expect(localStorage.getItem("paneWidth")).toBeNull();
    fireEvent.pointerUp(edge, { clientX: 890, pointerId: 1 });
    expect(screen.getByTestId("mac-window").dataset.resizing).toBeUndefined();
    expect(localStorage.getItem("paneWidth")).toBe("550");
    cleanup();
    show("/p/p1/threads");
    expect(paneW()).toBe("550px");
  });
});

describe("the sidebar", () => {
  beforeEach(() => {
    Element.prototype.setPointerCapture = vi.fn();
    window.innerWidth = 1440;
    localStorage.removeItem("sideHidden");
    localStorage.removeItem("sideWidth");
  });

  test("its button hides it and the one on the page brings it back; the choice is kept for the next window", async () => {
    show("/p/p1");
    expect(win().dataset.side).toBeUndefined();
    await userEvent.click(screen.getByRole("button", { name: "Hide Sidebar" }));
    expect(win().dataset.side).toBe("hidden");
    cleanup();
    show("/p/p1");
    expect(win().dataset.side).toBe("hidden");
    await userEvent.click(screen.getByRole("button", { name: "Show Sidebar" }));
    expect(win().dataset.side).toBeUndefined();
    expect(localStorage.getItem("sideHidden")).toBe("0");
  });

  test("Control Command S hides and shows it", () => {
    show("/p/p1");
    fireEvent.keyDown(window, { key: "s", ctrlKey: true, metaKey: true });
    expect(win().dataset.side).toBe("hidden");
    fireEvent.keyDown(window, { key: "s", ctrlKey: true, metaKey: true });
    expect(win().dataset.side).toBeUndefined();
  });

  test("dragging its edge resizes it between 200 and 320, and the width is kept", () => {
    show("/p/p1");
    const sideW = () => win().style.getPropertyValue("--side-w");
    expect(sideW()).toBe("240px");
    const edge = screen.getByTestId("side-edge");
    fireEvent.pointerDown(edge, { clientX: 240, pointerId: 1 });
    fireEvent.pointerMove(edge, { clientX: 300, pointerId: 1 });
    expect(sideW()).toBe("300px");
    expect(win().dataset.resizing).toBe("side");
    fireEvent.pointerMove(edge, { clientX: 600, pointerId: 1 });
    expect(sideW()).toBe("320px");
    fireEvent.pointerUp(edge, { clientX: 100, pointerId: 1 });
    expect(sideW()).toBe("200px");
    expect(localStorage.getItem("sideWidth")).toBe("200");
  });

  test("under 1000 wide with the pane open it is tucked away, and its button slides it over the chat", async () => {
    window.innerWidth = 900;
    show("/p/p1/threads");
    expect(win().dataset.side).toBeUndefined();
    await userEvent.click(screen.getByRole("button", { name: "Show Sidebar" }));
    expect(win().dataset.side).toBe("shown");
    expect(localStorage.getItem("sideHidden")).toBeNull();
  });

  test("the arrow keys move from row to row", async () => {
    show("/p/p1");
    const rows = within(screen.getByTestId("sidebar"));
    rows.getByTestId("side-inbox").focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(rows.getByTestId("side-schedules"));
    await userEvent.keyboard("{ArrowUp}{ArrowUp}");
    expect(document.activeElement).toBe(rows.getByTestId("side-search"));
  });
});

describe("the desk's keys", () => {
  test("Shift Command I opens Inbox and Shift Command M Machines", () => {
    show("/p/p1");
    fireEvent.keyDown(window, { key: "I", metaKey: true, shiftKey: true });
    expect(location.pathname).toBe("/inbox");
    fireEvent.keyDown(window, { key: "M", metaKey: true, shiftKey: true });
    expect(location.pathname).toBe("/machines");
  });

  test("Option Command Down and Up step through the projects in the sidebar's order", () => {
    show("/p/p1");
    fireEvent.keyDown(window, { key: "ArrowDown", metaKey: true, altKey: true });
    expect(location.pathname).toBe("/p/p2");
    fireEvent.keyDown(window, { key: "ArrowDown", metaKey: true, altKey: true });
    expect(location.pathname).toBe("/p/p2");
    fireEvent.keyDown(window, { key: "ArrowUp", metaKey: true, altKey: true });
    expect(location.pathname).toBe("/p/p1");
  });

  test("Command I opens the open project's settings, but not while you type", () => {
    show("/p/p1");
    const box = screen.getByRole("textbox", { name: "Message" });
    fireEvent.keyDown(box, { key: "i", metaKey: true });
    expect(projectSettingsOpen()).toBe("");
    fireEvent.keyDown(window, { key: "i", metaKey: true });
    expect(projectSettingsOpen()).toBe("p1");
    closeProjectSettings();
  });

  test("Command Z does what the toast offers, once", () => {
    show("/p/p1");
    const undo = vi.fn();
    toast("Resolved", "Undo", undo);
    fireEvent.keyDown(window, { key: "z", metaKey: true });
    fireEvent.keyDown(window, { key: "z", metaKey: true });
    expect(undo).toHaveBeenCalledTimes(1);
  });
});
