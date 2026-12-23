import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView } from "../../test/vm.ts";
import { ArtifactCard, ArtifactMade } from "./Card.tsx";
import { resetPages } from "./load.ts";
import { markSeen } from "./seen.ts";
import { ArtifactThumb } from "./Thumb.tsx";
import { bundlePath, fileURL } from "./words.ts";

const fetched: string[] = [];

beforeEach(() => {
  fetched.length = 0;
  resetPages();
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      fetched.push(url);
      return Promise.resolve(
        Response.json({
          url: `https://content.example/c/${fetched.length}/`,
          expires_ms: Date.now() + 3_600_000,
        }),
      );
    }),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("words", () => {
  test.each([
    ["index.md", "chart.png", "chart.png"],
    ["index.md", "./img/a b.png", "img/a b.png"],
    ["docs/index.md", "chart.png", "docs/chart.png"],
    ["docs/index.md", "../chart.png", "chart.png"],
    ["index.md", "img/a%20b.png", "img/a b.png"],
    ["index.md", "chart.png?x=1#top", "chart.png"],
  ])("in %s, %s is its own file %s", (entry, src, want) => {
    expect(bundlePath(entry, src)).toBe(want);
  });

  test.each([
    "https://x.example/t.png",
    "//x.example/t.png",
    "/etc/passwd",
    "data:image/png;base64,AAAA",
    "javascript:alert(1)",
    "../outside.png",
    "#top",
    "",
  ])("%j is no file of a doc at the top of its folder", (src) => {
    expect(bundlePath("index.md", src)).toBeUndefined();
  });

  test("a file's address names the version, and the path only when there is one", () => {
    expect(fileURL("p 1", "q4-plan", 2)).toBe("/v1/artifacts/p%201/q4-plan/raw?version=2");
    expect(fileURL("p1", "q4-plan", 2, "a/b.png")).toBe(
      "/v1/artifacts/p1/q4-plan/raw?version=2&path=a%2Fb.png",
    );
  });
});

const page = artifactVm({ name: "board", kind: "html", title: "Release board", version: 2, excerpt: "" });

test("a doc's preview is its first lines; a page's runs sandboxed and takes no clicks or keys", async () => {
  renderScreen(
    <>
      <ArtifactThumb a={page} />
      <ArtifactThumb a={artifactVm()} />
    </>,
  );
  const [web, doc] = screen.getAllByTestId("artifact-thumb");
  expect(doc?.textContent).toContain("Ship the team plan.");
  const frame = await screen.findByTestId("artifact-thumb-page");
  expect(fetched).toEqual(["/v1/artifacts/p1/board/open?version=2"]);
  expect(frame.getAttribute("sandbox")).toBe("allow-scripts");
  expect(frame.getAttribute("tabindex")).toBe("-1");
  expect(web?.hasAttribute("inert")).toBe(true);
  expect(web?.getAttribute("aria-hidden")).toBe("true");
});

test("a version not opened here says it is updated, until the page marks it seen", async () => {
  markSeen("p1", "q4-plan", 1);
  renderScreen(
    <>
      <ArtifactMade a={artifactVm()} as="line" />
      <ArtifactMade a={artifactVm({ version: 2 })} as="card" />
    </>,
  );
  expect(screen.getByRole("button", { name: "Open Q4 plan" }).className).toBe("frow");
  const changed = screen.getByRole("button", { name: "Open Q4 plan, updated" });
  expect(changed.className).toBe("file press fresh");
  await userEvent.click(changed);
  expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
  act(() => markSeen("p1", "q4-plan", 2));
  expect(screen.queryByRole("button", { name: "Open Q4 plan, updated" })).toBeNull();
});

test("a message's card shows the artifact as it is now, and its name while the project does not list it", async () => {
  const client = new FakeClient();
  const board = { name: "board", version: 2, title: "Release board", kind: "html" };
  renderScreen(<ArtifactCard project="p1" a={board} />, { client });
  expect(screen.getByTestId("artifact-card").textContent).toBe("Release board");
  expect(screen.queryByTestId("artifact-thumb")).toBeNull();
  client.chats.set("p1", chatView({ project: "p1", artifacts: [page] }));
  act(() => client.emit("chat:p1"));
  expect(await screen.findByTestId("artifact-thumb")).toBeTruthy();
  await userEvent.click(screen.getByTestId("artifact-card"));
  expect(location.pathname).toBe("/p/p1/artifacts/board");
});
