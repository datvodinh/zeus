import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { pullVm } from "../../test/vm.ts";
import { ChangesChip, CommitChip, GitMark, PullChip, QuoteChip } from "./index.ts";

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

test("PullChip takes its state from the pull request it names and opens it under the chat or thread it sits in", async () => {
  const pulls = [
    pullVm({ repo: "acme/site", number: 7, state: "merged" }),
    pullVm({ repo: "acme/other", number: 7 }),
  ];
  render(<PullChip repo="acme/site" number={7} pulls={pulls} base="/t/t1" />);
  const chip = screen.getByRole("button", { name: "Pull request 7, merged" });
  expect(chip.textContent).toBe("#7");
  expect(screen.getByTestId("git-mark").dataset.state).toBe("merged");
  await userEvent.click(chip);
  expect(location.pathname).toBe("/t/t1/pr/acme/site/7");
});

test("PullChip for a pull request nobody has heard of is neutral", () => {
  render(<PullChip repo="acme/site" number={9} pulls={[pullVm()]} base="/p/p1" />);
  expect(screen.getByRole("button", { name: "Pull request 9" })).toBeTruthy();
  expect(screen.getByTestId("git-mark").dataset.state).toBe("unknown");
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

test("QuoteChip can be dropped only where a way to drop it is given", async () => {
  const onDrop = vi.fn();
  render(<QuoteChip quote={{ path: "a.ts", startLine: 1, endLine: 1, side: "old" }} onDrop={onDrop} />);
  await userEvent.click(screen.getByRole("button", { name: "Remove the lines" }));
  expect(onDrop).toHaveBeenCalledTimes(1);
});
