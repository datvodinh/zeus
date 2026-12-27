import { act, cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { resetPages } from "../../components/artifacts/load.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { bodyVm } from "../../test/kindsKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView, threadVm } from "../../test/vm.ts";
import { ArtifactScreen } from "./ArtifactScreen.tsx";

const fetched: string[] = [];
let replies: (url: string) => Response;

beforeEach(() => {
  fetched.length = 0;
  resetPages();
  replies = () => new Response("no", { status: 404 });
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      fetched.push(url);
      return Promise.resolve(replies(url));
    }),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

const doc =
  "# Q4 plan\n\nShip the team plan.\n\n![Revenue](charts/revenue.png)\n\n![Tracker](https://x.example/t.png)";

function show(over: Parameters<typeof artifactVm>[0] = {}, wide = false) {
  const c = new FakeClient();
  c.bodies.set(doc, bodyVm({ sections: [{ anchor: "section:q4-plan", label: "Q4 plan", markdown: doc }] }));
  c.chats.set(
    "p1",
    chatView({
      artifacts: [artifactVm(over)],
      threads: [threadVm({ id: "th1", title: "Plan the quarter" })],
    }),
  );
  const place = wide ? "pane" : "main";
  renderScreen(<ArtifactScreen project="p1" name={over.name ?? "q4-plan"} />, { client: c, wide, place });
  return c;
}

const more = () => userEvent.click(screen.getByRole("button", { name: "More" }));

test("a doc is drawn as Markdown, with pictures from its own files and none from another host", async () => {
  replies = () => new Response(doc);
  show();
  expect(screen.getByTestId("title").textContent).toBe("Q4 plan");
  expect(screen.getByTestId("artifact-version").textContent).toBe("v1");
  const body = await screen.findByTestId("artifact-doc");
  expect(fetched[0]).toBe("/v1/artifacts/p1/q4-plan/raw?version=1");
  expect(body.querySelector("[role=heading]")?.textContent).toBe("Q4 plan");
  const pics = screen.getAllByTestId("markdown-image");
  expect(pics.map((p) => p.getAttribute("src"))).toEqual([
    "/v1/artifacts/p1/q4-plan/raw?version=1&path=charts%2Frevenue.png",
  ]);
  expect(body.textContent).toContain("Tracker");
  await more();
  expect(screen.queryByTestId("artifact-sandbox")).toBeNull();
});

test("a page runs in a sandboxed frame from its signed address, and its menu says what it can't do", async () => {
  replies = (url) =>
    url.includes("/open")
      ? Response.json({ url: "https://content.example/c/tok/", expires_ms: Date.now() + 3_600_000 })
      : new Response("no", { status: 404 });
  show({ name: "board", kind: "html", title: "Release board", entry: "index.html", excerpt: "" });
  const frame = await screen.findByTestId("artifact-frame");
  expect(fetched).toEqual(["/v1/artifacts/p1/board/open?version=1"]);
  expect(frame.getAttribute("src")).toBe("https://content.example/c/tok/");
  expect(frame.getAttribute("sandbox")).toBe("allow-scripts allow-forms");
  expect(frame.getAttribute("allow")).toBe("clipboard-write");
  expect(frame.getAttribute("referrerpolicy")).toBe("no-referrer");
  await more();
  await userEvent.click(screen.getByTestId("artifact-sandbox"));
  const about = screen.getByTestId("artifact-about");
  expect([...about.querySelectorAll(".facts b")].map((b) => b.textContent)).toEqual([
    "No internet",
    "Away from your session",
    "Checked before it was kept",
    "Never a sign-in page",
  ]);
});

test("the thread that made it stands beside the version, and the menu opens it", async () => {
  replies = () => new Response(doc);
  show({}, true);
  expect(screen.getByTestId("artifact-cap").textContent).toBe("Q4 planv1, Plan the quarter");
  await more();
  await userEvent.click(screen.getByTestId("artifact-thread"));
  expect(location.pathname).toBe("/t/th1");
});

test("a newer version waits behind Show vN", async () => {
  replies = () => new Response(doc);
  const c = show();
  await screen.findByTestId("artifact-doc");
  c.chats.set(
    "p1",
    chatView({ artifacts: [artifactVm({ version: 2, title: "Q4 plan, final", updatedMs: 9_000 })] }),
  );
  act(() => c.emit("chat:p1"));
  const updated = await screen.findByTestId("artifact-updated");
  expect(updated.textContent).toBe("Show v2");
  expect(updated.getAttribute("aria-label")).toBe("Updated to v2. Show it");
  expect(screen.getByTestId("artifact-version").textContent).toBe("v1");
  await userEvent.click(updated);
  expect(screen.getByTestId("artifact-version").textContent).toBe("v2");
  expect(screen.getByTestId("title").textContent).toBe("Q4 plan, final");
  await waitFor(() => expect(fetched.at(-1)).toBe("/v1/artifacts/p1/q4-plan/raw?version=2"));
  expect(screen.queryByTestId("artifact-updated")).toBeNull();
});

test("the title lists the versions, and an older one offers the way back", async () => {
  replies = () => new Response(doc);
  const c = show({ version: 2 }, true);
  c.on("artifactVersions", () => ({
    case: "artifactVersions",
    value: {
      versions: [
        { version: 2, note: "Cut the intro", createdMs: 2_000n },
        { version: 1, note: "", createdMs: 1_000n, title: "Q4 draft" },
      ],
    },
  }));
  await userEvent.click(screen.getByTestId("artifact-cap"));
  const rows = await screen.findAllByTestId("artifact-version-row");
  expect(rows[0]?.textContent).toContain("Cut the intro");
  await userEvent.click(rows[1] as HTMLElement);
  expect(screen.getByTestId("title").textContent).toBe("Q4 draft");
  await userEvent.click(screen.getByRole("button", { name: "Viewing v1 of 2. Back to v2" }));
  expect(screen.getByTestId("artifact-version").textContent).toBe("v2");
});

test("opening a version marks it seen in this browser", async () => {
  replies = () => new Response(doc);
  show({ version: 3 });
  await screen.findByTestId("artifact-doc");
  expect(JSON.parse(localStorage.getItem("artifacts-seen") ?? "{}")).toMatchObject({ "p1/q4-plan": 3 });
});

test("a comment on a part goes with its place, and to the agent unless you say no", async () => {
  replies = () => new Response(doc);
  const c = show();
  c.on("artifactCommentPost", () => ({ case: "artifactComment", value: {} }));
  await userEvent.click(await screen.findByRole("button", { name: "Comment on Q4 plan" }));
  await userEvent.click(screen.getByRole("switch", { name: "Tell the agent" }));
  await userEvent.type(screen.getByTestId("comment-text"), "Shorter{Enter}");
  const about = { project: "p1", name: "q4-plan", version: 1, label: "Q4 plan" };
  expect(c.sentOf("artifactCommentPost")).toEqual([
    { ...about, anchor: "section:q4-plan", text: "Shorter", toAgent: false },
  ]);
  await userEvent.keyboard("{Escape}");
  await userEvent.type(screen.getByRole("textbox", { name: "Comment" }), "Good");
  await userEvent.click(screen.getByRole("button", { name: "Send" }));
  expect(c.sentOf("artifactCommentPost")[1]).toEqual({ ...about, anchor: "", text: "Good", toAgent: true });
});

test("wide, it opens in a browser tab of its own; a phone has it as a page already", async () => {
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  replies = () => new Response(doc);
  show({}, true);
  await userEvent.click(screen.getByRole("button", { name: "Open in a New Tab" }));
  expect(open).toHaveBeenCalledWith("/p/p1/artifacts/q4-plan/full", "_blank", "noopener");
  cleanup();
  show();
  expect(screen.queryByTestId("artifact-window")).toBeNull();
  expect(screen.getByRole("button", { name: "Close" })).toBeTruthy();
});

test("an artifact the project no longer has says so, and Back goes to the files", async () => {
  renderScreen(<ArtifactScreen project="p1" name="gone" />);
  expect(screen.getByTestId("gone").textContent).toContain("This file is gone");
  await userEvent.click(screen.getByTestId("back"));
  expect(location.pathname).toBe("/p/p1/files");
});

test("a file that can't be read says so, and Try Again asks again", async () => {
  replies = () => new Response("the project's machine did not answer: timeout", { status: 503 });
  show();
  expect((await screen.findByTestId("artifact-failed")).textContent).toContain(
    "the project’s machine did not answer: timeout",
  );
  replies = () => new Response(doc);
  await userEvent.click(screen.getByTestId("try-again"));
  expect(await screen.findByTestId("artifact-doc")).toBeTruthy();
});
