import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Profiler } from "react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { closeProjectSettings, projectSettingsOpen } from "../../lib/projectSettings.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { hideToast, toast } from "../../lib/toast.ts";
import { project, renderScreen } from "../../test/render.tsx";
import { settingsClient } from "../../test/settingsKit.ts";
import { inboxView, loginVm, questionVm } from "../../test/vm.ts";
import { MacShell } from "./MacShell.tsx";
import { setPaneOpen } from "./pane.ts";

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

function AtPath({ onNewProject }: { onNewProject: () => void }) {
  return <MacShell path={usePath()} onNewProject={onNewProject} />;
}

type Init = NonNullable<Parameters<typeof project>[0]>;
const two: Init[] = [
  { id: "p1", name: "Site" },
  { id: "p2", name: "Billing" },
];

function show(path: string, over: { projects?: Init[]; archived?: Init[] } = {}) {
  history.replaceState(null, "", path);
  const client = settingsClient();
  const onNewProject = vi.fn();
  const rendered = vi.fn();
  renderScreen(
    <AuthContext.Provider value={session}>
      <Profiler id="window" onRender={rendered}>
        <AtPath onNewProject={onNewProject} />
      </Profiler>
    </AuthContext.Provider>,
    {
      client,
      wide: true,
      projects: (over.projects ?? two).map(project),
      archived: (over.archived ?? []).map(project),
    },
  );
  return { client, onNewProject, rendered };
}

const win = () => screen.getByTestId("mac-window");
const at = (testId: string) => screen.getByTestId(testId);
const width = (name: string) => win().style.getPropertyValue(name);
const goals = () => ["main", "pane"].map((id) => screen.queryByTestId(id)?.style.getPropertyValue("--goal"));
const hold = (key: string, over: KeyboardEventInit = {}) =>
  fireEvent.keyDown(window, { key, metaKey: true, ...over });
const goes = (path: string) => {
  act(() => navigate(path));
  return width("--way");
};
const lit = () =>
  [...at("places").querySelectorAll<HTMLElement>("[aria-current=page]")].map((r) => r.dataset.testid);

beforeEach(() => {
  sessionStorage.clear();
  window.innerWidth = 1440;
  Element.prototype.setPointerCapture = vi.fn();
});
afterEach(() => {
  act(() => closeProjectSettings());
});

describe("the window", () => {
  test("with no project it offers one, with Getting started under it and nowhere else", async () => {
    const { onNewProject } = show("/", { projects: [] });
    expect(at("first-run").textContent).toContain("Start your first project");
    expect(await within(at("first-run")).findByTestId("getting-started")).toBeTruthy();
    expect(within(at("sidebar")).queryByTestId("getting-started")).toBeNull();
    expect(screen.queryByTestId("open-threads")).toBeNull();
    await userEvent.click(at("first-new-project"));
    expect(onNewProject).toHaveBeenCalledTimes(1);
  });

  test("it is named after the open project, and after the app with none open", () => {
    document.title = "Product";
    show("/p/p2");
    expect(document.title).toBe("Billing");
    act(() => navigate("/inbox"));
    expect(document.title).toBe("Product");
  });

  test("a chat comes from where it lies in the list, down to Archived", () => {
    show("/p/p2", { archived: [{ id: "p3", name: "Old", archived: true }] });
    expect(["/p/p1", "/p/p2", "/archived", "/p/p1"].map(goes)).toEqual(["-1", "1", "1", "-1"]);
  });

  test("a lost connection is said under the title until it is back", async () => {
    const { client } = show("/p/p1");
    act(() => client.setConnection("offline"));
    expect((await screen.findByTestId("offline")).textContent).toContain("Connecting");
    act(() => client.setConnection("open"));
    await waitFor(() => expect(screen.queryByTestId("offline")).toBeNull());
  });
});

describe("the inspector", () => {
  test("its button opens the project's threads and closes them, and every project follows the choice", async () => {
    show("/p/p2");
    expect(screen.queryByTestId("pane")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Show Threads" }));
    expect(location.pathname).toBe("/p/p2/threads");
    expect(within(at("pane")).getByTestId("overview")).toBeTruthy();
    await userEvent.click(screen.getByRole("link", { name: "Site" }));
    expect(location.pathname).toBe("/p/p1/threads");
    await userEvent.click(screen.getByRole("button", { name: "Hide Threads" }));
    expect(location.pathname).toBe("/p/p1");
    expect(at("pane").hasAttribute("inert")).toBe(true);
    await waitFor(() => expect(screen.queryByTestId("pane")).toBeNull());
  });

  test("it opens again on what stood there before", async () => {
    show("/p/p1/files");
    await userEvent.click(at("open-threads"));
    await userEvent.click(at("open-threads"));
    expect(location.pathname).toBe("/p/p1/files");
  });

  test("its tabs are addresses, and the plus follows the tab", async () => {
    show("/p/p1/threads");
    const pane = within(at("pane"));
    await userEvent.click(pane.getByRole("button", { name: "New thread" }));
    expect(location.pathname).toBe("/p/p1/threads/new");
    expect(within(at("main")).getByTestId("chat-feed")).toBeTruthy();
    act(() => navigate("/p/p1/threads"));
    await userEvent.click(at("overview-schedules"));
    expect(location.pathname).toBe("/p/p1/schedules");
    expect(at("overview-schedules").getAttribute("aria-selected")).toBe("true");
    expect(at("new-schedule")).toBeTruthy();
  });

  test("the Inbox has none, and an empty Machines tab has nothing to show in it, so no room is kept for its button", () => {
    show("/inbox");
    for (const path of ["/inbox", "/machines"]) {
      act(() => navigate(path));
      expect(screen.queryByTestId("open-threads")).toBeNull();
      expect(at("mac-window").dataset.tools).toBeUndefined();
    }
    act(() => navigate("/p/p1"));
    expect(at("mac-window").dataset.tools).toBe("");
  });

  test("dragging its edge resizes it as you go, and the width is kept for the next window", () => {
    show("/p/p1/threads");
    const edge = at("pane-edge");
    fireEvent.pointerDown(edge, { clientX: 1026, pointerId: 1 });
    fireEvent.pointerMove(edge, { clientX: 890, pointerId: 1 });
    expect(width("--pane-w")).toBe("550px");
    expect(win().dataset.resizing).toBe("pane");
    expect(localStorage.getItem("paneWidth")).toBeNull();
    fireEvent.pointerUp(edge, { clientX: 890, pointerId: 1 });
    expect(win().dataset.resizing).toBeUndefined();
    cleanup();
    show("/p/p1/threads");
    expect(width("--pane-w")).toBe("550px");
  });

  test("a step of an edge moves the columns and renders neither page again", () => {
    const { rendered } = show("/p/p1/threads");
    for (const [id, name, from, by] of [
      ["pane-edge", "--pane-w", 1026, -4],
      ["side-edge", "--side-w", 312, 4],
    ] as const) {
      const edge = at(id);
      fireEvent.pointerDown(edge, { clientX: from, pointerId: 1 });
      fireEvent.pointerMove(edge, { clientX: from + by, pointerId: 1 });
      fireEvent.pointerMove(edge, { clientX: from + 2 * by, pointerId: 1 });
      rendered.mockClear();
      const was = Number.parseInt(width(name), 10);
      for (let step = 3; step < 9; step++)
        fireEvent.pointerMove(edge, { clientX: from + step * by, pointerId: 1 });
      expect(Number.parseInt(width(name), 10)).toBe(was + 24);
      expect(rendered).not.toHaveBeenCalled();
      fireEvent.pointerUp(edge, { clientX: from + 8 * by, pointerId: 1 });
      expect(Number.parseInt(width(name), 10)).toBe(was + 24);
    }
  });

  test("the lines of the page and of the pane have the width at once that their columns are on the way to", async () => {
    show("/p/p1");
    expect(goals()).toEqual(["1128px", undefined]);
    await userEvent.click(at("open-threads"));
    expect(goals()).toEqual(["714px", "414px"]);
    await userEvent.click(screen.getByRole("button", { name: "Hide Sidebar" }));
    expect(goals()).toEqual(["974px", "414px"]);
    await userEvent.click(at("open-threads"));
    expect(goals()[0]).toBe("1388px");
  });

  test("in a narrow window it keeps its width while it leaves, though the projects come back", async () => {
    window.innerWidth = 1000;
    show("/p/p1/threads");
    expect(goals()).toEqual(["534px", "414px"]);
    await userEvent.click(at("open-threads"));
    expect(goals()).toEqual(["688px", "414px"]);
  });

  test("while an edge is dragged lines break anew only when they no longer fit, and have all their room when it is let go", () => {
    show("/p/p1/threads");
    const edge = at("pane-edge");
    fireEvent.pointerDown(edge, { clientX: 1026, pointerId: 1 });
    const step = (clientX: number) => {
      fireEvent.pointerMove(edge, { clientX, pointerId: 1 });
      return goals();
    };
    expect(step(1022)).toEqual(["714px", "414px"]);
    expect(step(1006)).toEqual(["630px", "414px"]);
    expect(step(946)).toEqual(["630px", "414px"]);
    expect(step(898)).toEqual(["522px", "478px"]);
    fireEvent.pointerUp(edge, { clientX: 898, pointerId: 1 });
    expect(goals()).toEqual(["586px", "542px"]);
    fireEvent.pointerDown(edge, { clientX: 898, pointerId: 1 });
    step(800);
    fireEvent.pointerUp(edge, { clientX: 898, pointerId: 1 });
    expect(goals()).toEqual(["586px", "542px"]);
  });

  test("a sidebar that takes the page's room makes the pane narrower at each step", () => {
    window.innerWidth = 1200;
    localStorage.setItem("paneWidth", "460");
    show("/p/p1/threads");
    expect([width("--side-w"), width("--pane-w")]).toEqual(["260px", "460px"]);
    const edge = at("side-edge");
    fireEvent.pointerDown(edge, { clientX: 312, pointerId: 1 });
    fireEvent.pointerMove(edge, { clientX: 362, pointerId: 1 });
    expect([width("--side-w"), width("--pane-w")]).toEqual(["310px", "438px"]);
    fireEvent.pointerUp(edge, { clientX: 362, pointerId: 1 });
    expect([width("--side-w"), width("--pane-w")]).toEqual(["310px", "438px"]);
  });
});

describe("the Machines page", () => {
  test("it has the machines alone: the agents and the keys have icons and lists of their own", () => {
    show("/machines");
    expect(at("add-machine")).toBeTruthy();
    expect(screen.queryByRole("tablist")).toBeNull();
    expect(win().dataset.side).toBe("none");
    fireEvent.click(at("side-agents"));
    expect([win().dataset.side, at("side-title").textContent]).toEqual([undefined, "Agents"]);
    fireEvent.click(at("side-keys"));
    expect(at("side-title").textContent).toBe("Keys");
    expect(at("add-connection")).toBeTruthy();
  });
});

describe("the icons at the edge", () => {
  test("they go to their pages and mark the one that is open; Projects goes back to the project you came from", () => {
    show("/p/p2");
    for (const [icon, path] of [
      ["side-machines", "/machines"],
      ["side-agents", "/machines/agents"],
      ["side-keys", "/machines/connections"],
      ["side-schedules", "/schedules"],
      ["side-inbox", "/inbox"],
      ["side-chats", "/p/p2"],
    ] as const) {
      fireEvent.click(at(icon));
      expect(location.pathname).toBe(path);
      expect(lit()).toEqual([icon]);
    }
  });

  test("the Inbox carries its count, also while the projects are hidden", async () => {
    const { client } = show("/p/p1");
    client.inbox = inboxView({ logins: [loginVm()] });
    act(() => client.emit("inbox"));
    expect((await within(at("side-inbox")).findByTestId("inbox-badge")).textContent).toBe("1");
    expect(at("side-inbox").getAttribute("aria-label")).toBe("Inbox, 1 waiting");
    await userEvent.click(screen.getByRole("button", { name: "Hide Sidebar" }));
    expect(within(at("places")).getByTestId("inbox-badge").textContent).toBe("1");
  });

  test("the last one is who is signed in, and opens Settings over the page", async () => {
    show("/inbox");
    expect(at("side-account").getAttribute("aria-label")).toBe("sam@example.com, settings");
    await userEvent.click(at("side-account"));
    expect(location.pathname).toBe("/settings");
    expect(at("settings")).toBeTruthy();
    expect(within(at("main")).getByTestId("inbox")).toBeTruthy();
  });

  test("the arrow keys move from one to the next", async () => {
    show("/p/p1");
    at("side-inbox").focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(at("side-schedules"));
    await userEvent.keyboard("{ArrowUp}{ArrowUp}");
    expect(document.activeElement).toBe(at("side-chats"));
  });
});

describe("the sidebar", () => {
  test("in the Inbox what waits stands in the place of the projects", async () => {
    const { client } = show("/p/p1");
    client.inbox = inboxView({ logins: [loginVm()] });
    act(() => client.emit("inbox"));
    expect([at("side-title").textContent, screen.queryByTestId("inbox-list")]).toEqual(["Projects", null]);
    await userEvent.click(at("side-inbox"));
    expect(at("side-title").textContent).toBe("Inbox");
    expect(await within(at("inbox-list")).findAllByTestId("inbox-row")).toHaveLength(1);
    expect(at("side-projects").hasAttribute("inert")).toBe(true);
  });

  test("a chat opened from the Inbox has the way to its threads at the end of the header", async () => {
    const { client } = show("/inbox");
    client.inbox = inboxView({ questions: [questionVm({ id: "q1", project: "p1", thread: "" })] });
    act(() => client.emit("inbox"));
    await userEvent.click(await screen.findByRole("button", { name: "Show Threads" }));
    expect(location.pathname).toBe("/p/p1/threads");
  });

  test("the Inbox has a list only while something waits, and keeps what it has while it is read anew", async () => {
    const { client } = show("/inbox");
    const now = async (inbox: Parameters<typeof inboxView>[0]) => {
      client.inbox = inboxView(inbox);
      act(() => client.emit("inbox"));
      await act(() => new Promise((done) => requestAnimationFrame(done)));
      return [win().dataset.side, goals()[0]];
    };
    const none = ["hidden", "1388px"];
    const list = [undefined, "1128px"];
    expect(await now({})).toEqual(none);
    expect(await now({ loaded: false })).toEqual(none);
    expect(await now({ logins: [loginVm()] })).toEqual(list);
    expect(await now({ loaded: false })).toEqual(list);
    expect(await now({})).toEqual(none);
  });

  test("a project is its name; what it is doing is on its face and in its label", () => {
    show("/p/p1", {
      projects: [
        { id: "p1", name: "Site", activeThreads: 1, unread: 3 },
        { id: "p2", name: "Billing", activeThreads: 1, openQuestions: 2 },
        { id: "p3", name: "Docs", muted: true },
      ],
    });
    const rows = screen.getAllByTestId("project-row");
    expect(rows.map((r) => r.querySelector(".t-strong")?.textContent)).toEqual(["Site", "Billing", "Docs"]);
    expect(rows.map((r) => r.getAttribute("aria-label"))).toEqual([
      "Site, working",
      "Billing, needs you",
      "Docs, muted",
    ]);
    expect(rows.map((r) => within(r).getByTestId("glass").dataset.mood)).toEqual(["work", "ask", undefined]);
    expect(rows[0]?.getAttribute("aria-current")).toBe("page");
  });

  test("archived projects stand under the others with their number", async () => {
    show("/p/p1", { archived: [{ id: "p8", name: "Old" }] });
    expect(at("side-archived").textContent).toBe("Archived1");
    await userEvent.click(at("side-archived"));
    expect(location.pathname).toBe("/archived");
  });

  test("it hides and comes back by its buttons and Control Command S, and the choice is kept", async () => {
    show("/p/p1");
    expect(win().dataset.side).toBeUndefined();
    await userEvent.click(screen.getByRole("button", { name: "Hide Sidebar" }));
    expect(win().dataset.side).toBe("hidden");
    cleanup();
    show("/p/p1");
    expect(win().dataset.side).toBe("hidden");
    await userEvent.click(screen.getByRole("button", { name: "Show Sidebar" }));
    expect(win().dataset.side).toBeUndefined();
    hold("s", { ctrlKey: true });
    expect(win().dataset.side).toBe("hidden");
  });

  test("Agenda and Machines have the whole window, and no button or key of theirs hides the projects", () => {
    show("/p/p1");
    for (const path of ["/schedules", "/machines"]) {
      act(() => navigate(path));
      expect([win().dataset.side, goals()[0]]).toEqual(["none", "1388px"]);
      hold("s", { ctrlKey: true });
      expect(screen.queryByTestId("hide-sidebar") ?? screen.queryByTestId("show-sidebar")).toBeNull();
    }
    act(() => navigate("/inbox"));
    hold("s", { ctrlKey: true });
    expect([win().dataset.side, screen.queryByTestId("hide-sidebar")]).toEqual(["hidden", null]);
    act(() => navigate("/p/p1"));
    expect([win().dataset.side, at("hide-sidebar").getAttribute("title")]).toEqual([
      undefined,
      "Hide Sidebar (Ctrl Alt S)",
    ]);
  });

  test("the choice to hide the projects counts for them alone", async () => {
    const { client } = show("/p/p1");
    client.inbox = inboxView({ logins: [loginVm()] });
    act(() => client.emit("inbox"));
    await userEvent.click(at("hide-sidebar"));
    await userEvent.click(at("side-inbox"));
    expect([win().dataset.side, at("side-title").textContent]).toEqual([undefined, "Inbox"]);
    await userEvent.click(at("side-chats"));
    expect(win().dataset.side).toBe("hidden");
  });

  test("dragging its edge resizes it between 220 and 340, and the width is kept", () => {
    show("/p/p1");
    expect(width("--side-w")).toBe("260px");
    const edge = at("side-edge");
    fireEvent.pointerDown(edge, { clientX: 312, pointerId: 1 });
    fireEvent.pointerMove(edge, { clientX: 372, pointerId: 1 });
    expect(width("--side-w")).toBe("320px");
    expect(win().dataset.resizing).toBe("side");
    fireEvent.pointerMove(edge, { clientX: 700, pointerId: 1 });
    expect(width("--side-w")).toBe("340px");
    fireEvent.pointerUp(edge, { clientX: 100, pointerId: 1 });
    expect(localStorage.getItem("listWidth")).toBe("220");
  });

  test("under 1040 with the inspector open it is tucked away, slides over the page and leaves by a press beside it", async () => {
    window.innerWidth = 1039;
    show("/p/p1/threads");
    expect(win().dataset.side).toBe("tucked");
    await userEvent.click(at("show-sidebar"));
    expect(win().dataset.side).toBe("over");
    fireEvent.pointerDown(document.querySelector(".outside") as Element);
    expect(win().dataset.side).toBe("tucked");
    expect(localStorage.getItem("sideHidden")).toBeNull();
  });

  test("the arrow keys move from project to project", async () => {
    show("/p/p1");
    const [first, second] = screen.getAllByTestId("project-row");
    first?.focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(second);
    await userEvent.keyboard("{ArrowUp}");
    expect(document.activeElement).toBe(first);
  });
});

describe("the keys", () => {
  test("Command K and Control K open search and close it again", () => {
    show("/inbox");
    hold("k");
    expect(at("palette")).toBeTruthy();
    hold("K", { metaKey: false, ctrlKey: true });
    expect(screen.queryByTestId("palette")).toBeNull();
    hold("k", { metaKey: false });
    expect(screen.queryByTestId("palette")).toBeNull();
  });

  test("the address of search opens it, and closing it goes to the last project", async () => {
    localStorage.setItem("lastProject", "p2");
    show("/search");
    expect(await screen.findByTestId("palette")).toBeTruthy();
    fireEvent.keyDown(window, { key: "Escape" });
    await waitFor(() => expect(location.pathname).toBe("/p/p2"));
  });

  test("Shift Command I, A and M open Inbox, Agenda and Machines", () => {
    show("/p/p1");
    for (const [key, path] of [
      ["I", "/inbox"],
      ["A", "/schedules"],
      ["M", "/machines"],
    ] as const) {
      hold(key, { shiftKey: true });
      expect(location.pathname).toBe(path);
    }
  });

  test("Option Command Down and Up step through the projects as the sidebar lists them", () => {
    setPaneOpen(true);
    show("/p/p1/threads");
    hold("ArrowDown", { altKey: true });
    expect(location.pathname).toBe("/p/p2/threads");
    hold("ArrowDown", { altKey: true });
    expect(location.pathname).toBe("/p/p2/threads");
    hold("ArrowUp", { altKey: true });
    expect(location.pathname).toBe("/p/p1/threads");
  });

  test("Command I opens the open project's settings, but not while you type", () => {
    show("/p/p1");
    fireEvent.keyDown(screen.getByRole("textbox", { name: "Message" }), { key: "i", metaKey: true });
    expect(projectSettingsOpen()).toBe("");
    hold("i");
    expect(projectSettingsOpen()).toBe("p1");
  });

  test("Command Z takes back what the capsule offers, once", () => {
    show("/p/p1");
    const undo = vi.fn();
    act(() => toast("Resolved", "Undo", undo));
    hold("z");
    hold("z");
    expect(undo).toHaveBeenCalledTimes(1);
    act(() => hideToast());
  });
});
