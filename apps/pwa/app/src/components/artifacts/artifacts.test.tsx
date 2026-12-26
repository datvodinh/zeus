import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm } from "../../test/vm.ts";
import { ArtifactItem } from "./ArtifactItem.tsx";
import { markSeen } from "./seen.ts";
import { bundlePath, fileURL, kindIcon } from "./words.ts";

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

test.each([
  ["html", "window"],
  ["table", "table"],
  ["deck", "slides"],
  ["document", "docText"],
  ["something new", "docText"],
])("an artifact of the kind %s carries the icon %s", (kind, icon) => {
  expect(kindIcon(kind)).toBe(icon);
});

test("a row says the title and the thread, opens the artifact, and says when a version is new to you", async () => {
  markSeen("p1", "q4-plan", 1);
  renderScreen(
    <>
      <ArtifactItem a={artifactVm({ threadTitle: "Plan the quarter" })} />
      <ArtifactItem a={artifactVm({ version: 2 })} />
    </>,
  );
  const seen = screen.getByRole("button", { name: "Open Q4 plan" });
  expect([...seen.querySelectorAll(".w")].map((w) => w.textContent)).toEqual(["Q4 plan", "Plan the quarter"]);
  expect(seen.querySelector("img, iframe")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Open Q4 plan, updated" }));
  expect(location.pathname).toBe("/p/p1/artifacts/q4-plan");
  act(() => markSeen("p1", "q4-plan", 2));
  expect(screen.queryByRole("button", { name: "Open Q4 plan, updated" })).toBeNull();
});
