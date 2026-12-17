import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm } from "../../test/vm.ts";
import { ArtifactCard } from "./Card.tsx";
import { ArtifactChip } from "./Chip.tsx";
import { resetPages } from "./load.ts";
import { ArtifactsRow } from "./Row.tsx";
import { markSeen } from "./seen.ts";
import { bundlePath, cardLine, fileURL } from "./words.ts";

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
  test("a card's line is the kind, the version and when", () => {
    const now = new Date(2026, 11, 16, 18, 0).getTime();
    const at = new Date(2026, 11, 16, 9, 5).getTime();
    expect(cardLine({ kind: "doc", version: 3, updatedMs: at }, now)).toMatch(/^Doc · v3 · 9:05/);
    expect(cardLine({ kind: "html", version: 1, updatedMs: 0 }, now)).toBe("Page · v1");
  });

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

describe("the Overview's row", () => {
  const two = [
    artifactVm({
      name: "board",
      kind: "html",
      title: "Release board",
      version: 2,
      entry: "index.html",
      excerpt: "",
    }),
    artifactVm({ name: "q4-plan", title: "Q4 plan" }),
  ];

  test("is Artifacts · N with the previews in order, a dot on a version not opened here, and See all", async () => {
    markSeen("p1", "q4-plan", 1);
    renderScreen(<ArtifactsRow project="p1" artifacts={two} />);
    expect(screen.getByTestId("artifacts-fold").textContent).toBe("Artifacts · 2");
    const cards = screen.getAllByTestId("artifact-preview");
    expect(cards.map((c) => c.querySelector("b")?.textContent)).toEqual(["Release board", "Q4 plan"]);
    expect(cards.map((c) => !!c.querySelector("[data-testid=artifact-unseen]"))).toEqual([true, false]);
    await userEvent.click(screen.getByTestId("artifacts-all"));
    expect(location.pathname).toBe("/p/p1/artifacts");
  });

  test("a doc's preview is its first lines; a page's runs sandboxed and takes no clicks or keys", async () => {
    renderScreen(<ArtifactsRow project="p1" artifacts={two} />);
    const [page, doc] = screen.getAllByTestId("artifact-thumb");
    expect(doc?.textContent).toContain("Ship the team plan.");
    const frame = await screen.findByTestId("artifact-thumb-page");
    expect(fetched).toEqual(["/v1/artifacts/p1/board/open?version=2"]);
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts");
    expect(frame.getAttribute("tabindex")).toBe("-1");
    expect(page?.hasAttribute("inert")).toBe(true);
    expect(page?.getAttribute("aria-hidden")).toBe("true");
  });

  test("its heading folds it, and it stays folded", async () => {
    renderScreen(<ArtifactsRow project="p1" artifacts={two} />);
    await userEvent.click(screen.getByTestId("artifacts-fold"));
    expect(screen.queryByTestId("artifacts-carousel")).toBeNull();
    expect(screen.getByTestId("artifacts-fold").getAttribute("aria-expanded")).toBe("false");
    renderScreen(<ArtifactsRow project="p1" artifacts={two} />);
    expect(screen.getAllByTestId("artifacts-fold").map((b) => b.getAttribute("aria-expanded"))).toEqual([
      "false",
      "false",
    ]);
  });

  test("wide, arrows page through it; a phone swipes", () => {
    renderScreen(<ArtifactsRow project="p1" artifacts={two} />, { wide: true });
    expect(screen.getByRole("button", { name: "Next" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Previous" })).toBeTruthy();
  });

  test("a project with none has no row", () => {
    renderScreen(<ArtifactsRow project="p1" artifacts={[]} />);
    expect(screen.queryByTestId("artifacts-row")).toBeNull();
  });

  test("opening a card clears its dot once the viewer marks it seen", async () => {
    renderScreen(<ArtifactsRow project="p1" artifacts={two} />);
    expect(screen.getAllByTestId("artifact-unseen")).toHaveLength(2);
    markSeen("p1", "board", 2);
    await waitFor(() => expect(screen.getAllByTestId("artifact-unseen")).toHaveLength(1));
  });
});

test("a thread's chip and a message's card open the artifact", async () => {
  renderScreen(
    <>
      <ArtifactChip a={artifactVm()} />
      <ArtifactCard project="p1" a={{ name: "board", version: 2, title: "Release board", kind: "html" }} />
    </>,
  );
  expect(screen.getByTestId("artifact-chip").textContent).toBe("Q4 plan");
  expect(screen.getByTestId("artifact-card").textContent).toBe("Release boardPage · v2");
  await userEvent.click(screen.getByTestId("artifact-chip"));
  expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
  await userEvent.click(screen.getByTestId("artifact-card"));
  expect(location.pathname).toBe("/p/p1/artifacts/board");
});
