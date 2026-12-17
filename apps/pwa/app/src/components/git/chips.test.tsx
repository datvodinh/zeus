import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { ChangesChip, CommitChip, GitMark, QuoteChip } from "./index.ts";

test.each([
  [1, 3, 0, "1 file", "+3 −0"],
  [4, 10, 2, "4 files", "+10 −2"],
  [2, 0, 0, "2 files", ""],
])(
  "ChangesChip with %i files reads %s %s and opens the thread's changes",
  async (files, additions, deletions, a, b) => {
    render(<ChangesChip thread="t1" changes={{ files, additions, deletions, asOfMs: 0 }} />);
    const chip = screen.getByTestId("changes-chip");
    expect(chip.querySelector("b")?.textContent).toBe(a);
    expect(chip.querySelector(".mono")?.textContent).toBe(b);
    await userEvent.click(chip);
    expect(location.pathname).toBe("/t/t1/changes");
  },
);

test("CommitChip shows seven characters of the hash and links to the commit in a new tab", () => {
  render(<CommitChip sha="0123456789abcdef" url="https://github.com/acme/site/commit/0123456789abcdef" />);
  const chip = screen.getByTestId("commit-chip");
  expect(chip.textContent).toBe("0123456");
  expect(chip.getAttribute("href")).toBe("https://github.com/acme/site/commit/0123456789abcdef");
  expect(chip.getAttribute("target")).toBe("_blank");
  expect(chip.getAttribute("rel")).toBe("noreferrer");
});

test.each([
  ["open", "open"],
  ["merged", "merged"],
  ["closed", "closed"],
  ["draft", "draft"],
  ["queued", "queued"],
  ["", "unknown"],
])("GitMark for state %j is marked %s", (state, want) => {
  render(<GitMark state={state} />);
  const mark = screen.getByTestId("git-mark");
  expect(mark.dataset.state).toBe(want);
  expect(mark.className).toBe(`gmark ${want}`);
  expect(mark.querySelector("svg")).not.toBeNull();
});

test.each([
  [3, 3, "3"],
  [3, 9, "3–9"],
])("QuoteChip names the file and lines %i to %i as %s", (startLine, endLine, lines) => {
  render(<QuoteChip quote={{ path: "src/app/main.ts", startLine, endLine, side: "new" }} />);
  const chip = screen.getByTestId("quote-chip");
  expect(chip.textContent).toBe(`main.ts${lines}`);
  expect(chip.getAttribute("title")).toBe("src/app/main.ts");
  expect(screen.queryByTestId("quote-drop")).toBeNull();
});
