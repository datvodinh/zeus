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

test("one paragraph flows as a single line span, with no block wrapper", () => {
  const { container } = show("just words");
  expect(container.querySelector(".md")).toBeNull();
  expect(container.querySelector(".md-line")?.textContent).toBe("just words");
});

test("several blocks sit in the md wrapper", () => {
  const { container } = show("# Title\n\nwords");
  expect(container.querySelector(".md")?.children).toHaveLength(2);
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

  test("marks inside code stay as typed", () => {
    expect(html("`**not bold**`")).toContain("<code>**not bold**</code>");
  });

  test.each(["2 * 3 * 4", "snake_case_name", "a ** b", "`unclosed", "~~unclosed"])(
    "%j has no marks and stays text",
    (text) => {
      const { container } = show(text);
      expect(container.querySelector(".md-line")?.innerHTML).toBe(text);
    },
  );

  test("a link opens in a new tab without the opener", () => {
    show("see [the docs](https://example.com/a?b=1) now");
    const a = screen.getByRole("link", { name: "the docs" });
    expect(a.getAttribute("href")).toBe("https://example.com/a?b=1");
    expect(a.getAttribute("target")).toBe("_blank");
    expect(a.getAttribute("rel")).toBe("noreferrer");
  });

  test("a bare address is a link that reads as code, without the sentence's closing mark", () => {
    show("Look at https://example.com/x.");
    const a = screen.getByRole("link");
    expect(a.getAttribute("href")).toBe("https://example.com/x");
    expect(a.querySelector("code")?.textContent).toBe("https://example.com/x");
  });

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
  test("a heading keeps its real level for readers and draws at most as level 3", () => {
    show("##### Small\n\nwords");
    const h = screen.getByRole("heading", { name: "Small" });
    expect(h.getAttribute("aria-level")).toBe("5");
    expect(h.className).toBe("md-h md-h3");
  });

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

  test("code shows its language and its text as typed, with no inline marks", () => {
    show("```ts\nconst a = **1**;\n```\n");
    const code = screen.getByTestId("markdown-code");
    expect(code.querySelector(".md-lang span")?.textContent).toBe("ts");
    expect(code.querySelector("pre")?.innerHTML).toBe("const a = **1**;");
  });

  test("code without a language keeps the line for Copy alone", () => {
    show("```\nx\n```\n");
    const head = screen.getByTestId("markdown-code").querySelector(".md-lang");
    expect(head?.querySelector("span")?.textContent).toBe("");
    expect(within(head as HTMLElement).getByRole("button", { name: "Copy" })).toBeTruthy();
  });

  test("Copy puts the code on the clipboard as typed and says so for a moment", async () => {
    const user = userEvent.setup();
    show("```sh\npnpm test --run\n```\n");
    await user.click(screen.getByRole("button", { name: "Copy" }));
    expect(await navigator.clipboard.readText()).toBe("pnpm test --run");
    expect(screen.getByRole("button", { name: "Copied" })).toBeTruthy();
  });

  test("a quote holds its own blocks", () => {
    show("> # Inside\n> words");
    const q = screen.getByTestId("markdown-quote");
    expect(within(q).getByRole("heading", { name: "Inside" })).toBeTruthy();
    expect(q.querySelector("p")?.textContent).toBe("words");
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

  test("a rule is a separator", () => {
    show("above\n\n---\n\nbelow");
    expect(screen.getByRole("separator")).toBeTruthy();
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
    expect(tag.className).toContain("needs");
    expect(screen.getByText("you").tagName).toBe("STRONG");
    await userEvent.click(tag);
    expect(location.pathname).toBe("/t/t1");
  });

  test("a pull request and a commit named in a list item are chips", () => {
    show("- opened [pr](pr:acme/site#7)\n- at [c](commit:acme/site@abcdef123)", at);
    expect(screen.getByRole("button", { name: "Pull request 7, merged" })).toBeTruthy();
    expect(screen.getByTestId("commit-chip").textContent).toBe("abcdef1");
  });

  test("without the feed's names, a thread link stays the text it was", () => {
    show("Started [x](thread:t1)");
    expect(screen.queryByTestId("thread-tag")).toBeNull();
    expect(screen.getByTestId("root").textContent).toBe("Started [x](thread:t1)");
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
