import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { pullVm } from "../../test/vm.ts";
import { CommitChip, PullChip, QuoteChip } from "./index.ts";

test("CommitChip shows seven characters of the hash and links to the commit in a new tab", () => {
  render(<CommitChip sha="0123456789abcdef" url="https://github.com/acme/site/commit/0123456789abcdef" />);
  const chip = screen.getByTestId("commit-chip");
  expect(chip.textContent).toBe("0123456");
  expect(chip.getAttribute("href")).toBe("https://github.com/acme/site/commit/0123456789abcdef");
  expect(chip.getAttribute("target")).toBe("_blank");
  expect(chip.getAttribute("rel")).toBe("noreferrer");
});

test("PullChip says the state of a pull request it knows and opens it where it stands", async () => {
  const pulls = [pullVm({ state: "draft", checks: "running" })];
  render(
    <>
      <PullChip repo="acme/site" number={7} pulls={pulls} base="/t/t1" />
      <PullChip repo="acme/site" number={8} pulls={pulls} base="/p/p1" />
    </>,
  );
  const known = screen.getByRole("button", { name: "Pull request 7, draft" });
  expect(known.textContent).toBe("#7");
  expect(known.title).toBe("Fix the login page\n#7, draft, checks running");
  expect(screen.getByRole("button", { name: "Pull request 8" }).dataset.state).toBe("unknown");
  await userEvent.click(known);
  expect(location.pathname).toBe("/t/t1/pr/acme/site/7");
});

test.each([
  [3, 3, "main.ts line 3"],
  [3, 9, "main.ts lines 3–9"],
])("QuoteChip names the file and lines %i to %i as %s", (startLine, endLine, words) => {
  render(<QuoteChip quote={{ path: "src/app/main.ts", startLine, endLine, side: "new" }} />);
  const chip = screen.getByTestId("quote-chip");
  expect(chip.textContent).toBe(words);
  expect(chip.getAttribute("title")).toBe("src/app/main.ts");
});
