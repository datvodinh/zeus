import { CheckRunSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { Checks, checksWord } from "./Checks.tsx";

const run = (name: string, state: string, over: { detail?: string; url?: string } = {}) =>
  create(CheckRunSchema, { name, state, ...over });
const mixed = [run("lint", "failed"), run("build", "running"), run("unit", "passed"), run("e2e", "passed")];

describe("checksWord", () => {
  test.each([
    ["failed", mixed, "1 failed"],
    ["running", mixed, "1 running"],
    ["passed", mixed, "2 passed"],
    ["failed", [], "Failed"],
    ["running", [], "Running"],
    ["passed", [], "Passed"],
    ["none", mixed, ""],
    ["unknown", mixed, ""],
    ["", mixed, ""],
  ])("state %j counts its own kind: %#", (state, checks, want) => {
    expect(checksWord(state, checks)).toBe(want);
  });
});

describe("Checks", () => {
  test.each([
    ["denied", "passed", true],
    ["unknown", "unknown", false],
    ["none", "none", false],
    ["empty", "", false],
  ])("nothing is shown when the checks are %s", (_, state, denied) => {
    render(<Checks state={state} checks={mixed} denied={denied} />);
    expect(screen.queryByTestId("checks")).toBeNull();
  });

  test("passing checks start closed with their count; the row opens and closes the list", async () => {
    render(<Checks state="passed" checks={mixed} denied={false} />);
    const row = screen.getByTestId("checks-row");
    expect(row.textContent).toContain("2 passed");
    expect(row.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryAllByTestId("check")).toHaveLength(0);
    await userEvent.click(row);
    expect(row.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getAllByTestId("check")).toHaveLength(4);
    await userEvent.click(row);
    expect(screen.queryAllByTestId("check")).toHaveLength(0);
  });

  test("a failure opens the list by itself, and it can be closed", async () => {
    render(<Checks state="failed" checks={mixed} denied={false} />);
    expect(screen.getAllByTestId("check")).toHaveLength(4);
    await userEvent.click(screen.getByTestId("checks-row"));
    expect(screen.queryAllByTestId("check")).toHaveLength(0);
  });

  test("a check says its detail, or its state in words; one with a URL is a link in a new tab", () => {
    render(
      <Checks
        state="failed"
        denied={false}
        checks={[
          run("unit", "failed", { detail: "2 tests failed", url: "https://ci.test/1" }),
          run("docs", "skipped"),
          run("odd", "queued"),
        ]}
      />,
    );
    const [unit, docs, odd] = screen.getAllByTestId("check");
    expect(unit?.tagName).toBe("A");
    expect(unit?.getAttribute("href")).toBe("https://ci.test/1");
    expect(unit?.getAttribute("target")).toBe("_blank");
    expect(unit?.textContent).toContain("2 tests failed");
    expect(docs?.tagName).toBe("DIV");
    expect(docs?.textContent).toContain("Skipped");
    expect(odd?.textContent).toContain("queued");
  });
});
