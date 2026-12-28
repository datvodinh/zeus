import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { pullVm, threadVm } from "../test/vm.ts";
import { markdown } from "./Markdown.tsx";

const show = (text: string, at?: Parameters<typeof markdown>[1]) =>
  render(<div data-testid="root">{markdown(text, at)}</div>);
const html = (text: string) => {
  const { container } = show(text);
  return container.querySelector("[data-testid=root]")?.innerHTML ?? "";
};

test("several blocks sit in the md wrapper", () => {
  const { container } = show("# Title\n\nwords");
  expect(container.querySelector(".md")?.children).toHaveLength(2);
});

const row = (text: string) => !!show(text).container.querySelector(".md-row");

test("words of one row say so, and more of them do not", () => {
  expect([row("On it."), row("# Done"), row("On it.\nSoon."), row("On it.\n\nSoon.")]).toEqual([
    true,
    true,
    false,
    false,
  ]);
});

describe("inline marks", () => {
  test.each([
    ["a `code` b", "<code>code</code>"],
    ["a **bold** b", "<strong>bold</strong>"],
    ["a __bold__ b", "<strong>bold</strong>"],
    ["a *it* b", "<em>it</em>"],
    ["a _it_ b", "<em>it</em>"],
    ["a ~~gone~~ b", "<s>gone</s>"],
    ["**bold with *it* inside**", "<strong>bold with <em>it</em> inside</strong>"],
  ])("%j renders %s", (text, want) => {
    expect(html(text)).toContain(want);
  });

  test.each(["2 * 3 * 4", "snake_case_name", "a ** b", "`unclosed", "~~unclosed"])(
    "%j has no marks and stays text",
    (text) => {
      const { container } = show(text);
      expect(container.querySelector(".md-line")?.innerHTML).toBe(text);
    },
  );

  test.each(["[x](javascript:alert(1))", "[x](data:text/html,hi)", "[x](/relative)"])(
    "%j is not made a link",
    (text) => {
      show(text);
      expect(screen.queryByRole("link")).toBeNull();
    },
  );

  test("markup in the text is shown as text, never as elements", () => {
    const { container } = show('<img src=x onerror="alert(1)"> **b**');
    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toContain("<img src=x");
  });
});

describe("blocks", () => {
  test("a list shows markers, indents nested items and reads tasks as done or not", () => {
    show("1. one\n   - inner\n- [x] shipped\n- [ ] waiting");
    const items = within(screen.getByRole("list")).getAllByRole("listitem");
    expect(items.map((i) => i.textContent)).toEqual(["1.one", "•inner", "shipped", "waiting"]);
    expect(items[1]?.style.paddingLeft).toBe("18px");
    expect(
      within(items[2] as HTMLElement)
        .getByRole("img")
        .getAttribute("aria-label"),
    ).toBe("Done");
    expect(items[2]?.className).toBe("md-item done");
    expect(
      within(items[3] as HTMLElement)
        .getByRole("img")
        .getAttribute("aria-label"),
    ).toBe("Not done");
  });

  test("Copy puts the code on the clipboard as typed and says so for a moment", async () => {
    const user = userEvent.setup();
    show("```sh\npnpm test --run\n```\n");
    await user.click(screen.getByRole("button", { name: "Copy" }));
    expect(await navigator.clipboard.readText()).toBe("pnpm test --run");
    expect(screen.getByRole("button", { name: "Copied" })).toBeTruthy();
  });

  test("a table aligns its columns and marks its cells", () => {
    show("| Name | N |\n|:-:|--:|\n| **a** | 1 |");
    const t = screen.getByRole("table");
    const heads = within(t).getAllByRole("columnheader");
    expect(heads.map((h) => [h.textContent, h.style.textAlign])).toEqual([
      ["Name", "center"],
      ["N", "right"],
    ]);
    const cells = within(t).getAllByRole("cell");
    expect(cells[0]?.innerHTML).toBe("<strong>a</strong>");
    expect(cells[1]?.style.textAlign).toBe("right");
  });
});

describe("names", () => {
  const at = {
    threads: [threadVm({ id: "t1", title: "Fix currency", state: "needs_you" })],
    pulls: [pullVm({ repo: "acme/site", number: 7, state: "merged" })],
    base: "/p/p1",
  };

  test("a thread named in the words is a live tag with the thread's own title, beside the marks", async () => {
    show("Started [x](thread:t1) for **you**", at);
    const tag = screen.getByTestId("thread-tag");
    expect(tag.textContent).toBe("Fix currency");
    expect(screen.getByText("you").tagName).toBe("STRONG");
    await userEvent.click(tag);
    expect(location.pathname).toBe("/t/t1");
  });

  test("a pull request and a commit named in a list item are chips", () => {
    show("- opened [pr](pr:acme/site#7)\n- at [c](commit:acme/site@abcdef123)", at);
    expect(screen.getByRole("button", { name: "Pull request 7, merged" })).toBeTruthy();
    expect(screen.getByTestId("commit-chip").textContent).toBe("abcdef1");
  });
});

const pics = (src: string) => (src.startsWith("http") ? undefined : `/files/${src}`);

describe("a document's pictures", () => {
  test("a picture a document holds is drawn from its file; one elsewhere shows its words", () => {
    render(
      <div data-testid="root">
        {markdown("# Report\n\n![Revenue](rev.png)\n\n![Pixel](https://x.example/p.png)", undefined, pics)}
      </div>,
    );
    const img = screen.getByTestId("markdown-image");
    expect(img.getAttribute("src")).toBe("/files/rev.png");
    expect(img.getAttribute("alt")).toBe("Revenue");
    expect(screen.getAllByTestId("markdown-image")).toHaveLength(1);
    expect(screen.getByTestId("root").textContent).toContain("Pixel");
  });

  test("a message draws no picture at all", () => {
    show("![Revenue](rev.png)\n\nmore");
    expect(screen.queryByTestId("markdown-image")).toBeNull();
  });
});
