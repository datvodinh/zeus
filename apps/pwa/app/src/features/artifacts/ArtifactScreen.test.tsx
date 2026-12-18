import { act, screen, waitFor } from "@testing-library/react";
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
  renderScreen(<ArtifactScreen project="p1" name={over.name ?? "q4-plan"} />, { client: c, wide });
  return c;
}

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
  expect(screen.queryByTestId("artifact-sandbox")).toBeNull();
});

test("a page runs in a sandboxed frame from its signed address, under the strip that says what it can't do", async () => {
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
  await userEvent.click(screen.getByTestId("artifact-sandbox"));
  const about = screen.getByTestId("artifact-about");
  expect([...about.querySelectorAll("b")].map((b) => b.textContent)).toEqual([
    "No internet",
    "Away from your session",
    "Checked before it was kept",
    "Never a sign-in page",
  ]);
});

test("the line under the title names the thread that made it, and opens it", async () => {
  replies = () => new Response(doc);
  show();
  const line = screen.getByTestId("artifact-thread");
  expect(line.textContent).toContain("Plan the quarter");
  await userEvent.click(line);
  expect(location.pathname).toBe("/t/th1");
});

test("a newer version waits behind Updated to vN, and Show brings it", async () => {
  replies = () => new Response(doc);
  const c = show();
  await screen.findByTestId("artifact-doc");
  c.chats.set(
    "p1",
    chatView({ artifacts: [artifactVm({ version: 2, title: "Q4 plan, final", updatedMs: 9_000 })] }),
  );
  act(() => c.emit("chat:p1"));
  const updated = await screen.findByTestId("artifact-updated");
  expect(updated.textContent).toBe("Updated to v2Show");
  expect(screen.getByTestId("artifact-version").textContent).toBe("v1");
  await userEvent.click(updated);
  expect(screen.getByTestId("artifact-version").textContent).toBe("v2");
  expect(screen.getByTestId("title").textContent).toBe("Q4 plan, final");
  await waitFor(() => expect(fetched.at(-1)).toBe("/v1/artifacts/p1/q4-plan/raw?version=2"));
  expect(screen.queryByTestId("artifact-updated")).toBeNull();
});

test("opening a version marks it seen in this browser", async () => {
  replies = () => new Response(doc);
  show({ version: 3 });
  await screen.findByTestId("artifact-doc");
  expect(JSON.parse(localStorage.getItem("artifacts-seen") ?? "{}")).toEqual({ "p1/q4-plan": 3 });
});

test("wide, it fills the window and Escape puts it back in the pane", async () => {
  replies = () => new Response(doc);
  show({}, true);
  await screen.findByTestId("artifact-doc");
  await userEvent.click(screen.getByRole("button", { name: "Fill the window" }));
  expect(screen.getByTestId("artifact-viewer").className).toBe("aview full");
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  await userEvent.keyboard("{Escape}");
  expect(screen.getByTestId("artifact-viewer").className).toBe("aview");
});

test("on a phone there is no fill button: the viewer is a page of its own", () => {
  replies = () => new Response(doc);
  show();
  expect(screen.queryByTestId("artifact-fill")).toBeNull();
  expect(screen.getByRole("button", { name: "Back" })).toBeTruthy();
});

test("an artifact the project no longer has says so and offers See all", async () => {
  const c = new FakeClient();
  renderScreen(<ArtifactScreen project="p1" name="gone" />, { client: c });
  await userEvent.click(screen.getByRole("button", { name: "See all artifacts" }));
  expect(location.pathname).toBe("/p/p1/artifacts");
});

test("a file that can't be read says so, and Try Again asks again", async () => {
  replies = () => new Response("down", { status: 503 });
  show();
  expect((await screen.findByTestId("artifact-failed")).textContent).toContain(
    "Couldn’t reach the project’s computer.",
  );
  replies = () => new Response(doc);
  await userEvent.click(screen.getByTestId("try-again"));
  expect(await screen.findByTestId("artifact-doc")).toBeTruthy();
});
