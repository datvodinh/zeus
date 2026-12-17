import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { pullVm, threadVm } from "../test/vm.ts";
import { tagged } from "./tagged.tsx";

const at = {
  threads: [threadVm({ id: "t1", title: "Fix currency", state: "done" })],
  pulls: [pullVm({ repo: "acme/site", number: 7, state: "draft" })],
  base: "/t/t9",
};

test("a known thread shows its own title and its state's icon; an unknown one the label it was given", () => {
  render(<p>{tagged("[old name](thread:t1) and [Other](thread:t2)", at)}</p>);
  const [known, unknown] = screen.getAllByTestId("thread-tag");
  expect(known?.textContent).toBe("Fix currency");
  expect(known?.querySelector(".tic")?.getAttribute("data-look")).toBe("done");
  expect(unknown?.textContent).toBe("Other");
  expect(unknown?.querySelector(".tic")?.getAttribute("data-look")).toBe("idle");
});

test("a pull request chip opens the pull request under the feed it sits in", async () => {
  render(<p>{tagged("see https://github.com/acme/site/pull/7 please", at)}</p>);
  const chip = screen.getByRole("button", { name: "Pull request 7, draft" });
  expect(screen.getByTestId("git-mark").dataset.state).toBe("draft");
  await userEvent.click(chip);
  expect(location.pathname).toBe("/t/t9/pr/acme/site/7");
});

test("a commit is a link to GitHub showing seven characters, and the text around the tags is kept", () => {
  const { container } = render(<p>{tagged("at [c](commit:acme/site@0123456789abcdef) now", at)}</p>);
  const chip = screen.getByTestId("commit-chip");
  expect(chip.textContent).toBe("0123456");
  expect(chip.getAttribute("href")).toBe("https://github.com/acme/site/commit/0123456789abcdef");
  expect(container.textContent).toBe("at 0123456 now");
});
