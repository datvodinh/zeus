import { describe, expect, test } from "vitest";
import { type Block, blocks } from "./markdownBlocks.ts";

const kinds = (text: string) => blocks(text).map((b) => b.kind);
const only = <K extends Block["kind"]>(text: string, kind: K): Extract<Block, { kind: K }> => {
  const all = blocks(text);
  expect(all.map((b) => b.kind)).toEqual([kind]);
  return all[0] as Extract<Block, { kind: K }>;
};

describe("paragraphs", () => {
  test("an empty line starts a new paragraph", () => {
    expect(blocks("one\n\n\ntwo")).toEqual([
      { kind: "para", text: "one" },
      { kind: "para", text: "two" },
    ]);
  });
});

describe("headings", () => {
  test.each([
    ["# Title", 1, "Title"],
    ["### Deep", 3, "Deep"],
    ["###### Six", 6, "Six"],
    ["## Closed ##", 2, "Closed"],
    ["#   Spaced", 1, "Spaced"],
  ])("%j is a level %d heading %j", (text, level, want) => {
    expect(blocks(text)).toEqual([{ kind: "heading", level, text: want }]);
  });

  test.each(["#NoSpace", "####### seven", "#"])("%j is not a heading", (text) => {
    expect(kinds(text)).toEqual(["para"]);
  });
});

describe("code", () => {
  test("a fence still open at the end (text arriving) runs to the end", () => {
    expect(blocks("before\n```sh\nnpm test\n- not a list")).toEqual([
      { kind: "para", text: "before" },
      { kind: "code", lang: "sh", text: "npm test\n- not a list" },
    ]);
  });

  test("text after the closing fence is read as Markdown again", () => {
    expect(kinds("```\ncode\n```\n# Title")).toEqual(["code", "heading"]);
  });
});

describe("rules", () => {
  test.each(["---", "***", "___", "- - -", "*****", "_ _ _ _"])("%j is a rule", (text) => {
    expect(blocks(text)).toEqual([{ kind: "rule" }]);
  });

  test.each(["--", "-*-", "--- text"])("%j is not a rule", (text) => {
    expect(kinds(text)).not.toContain("rule");
  });

  test("a rule inside a list ends the list", () => {
    expect(kinds("- a\n---\n- b")).toEqual(["list", "rule", "list"]);
  });
});

describe("quotes", () => {
  test("quoted lines are parsed as Markdown of their own", () => {
    const q = only("> # Title\n> words\n>\n> - item", "quote");
    expect(q.blocks.map((b) => b.kind)).toEqual(["heading", "para", "list"]);
  });

  test("a lone > is an empty quote", () => {
    expect(blocks(">")).toEqual([{ kind: "quote", blocks: [] }]);
  });
});

describe("lists", () => {
  test("one empty line between items keeps the list; text after an empty line ends it", () => {
    expect(only("- a\n\n- b", "list").items).toHaveLength(2);
    expect(kinds("- a\n\nwords")).toEqual(["list", "para"]);
    expect(kinds("- a\n\n\n- b")).toEqual(["list", "list"]);
  });
});

describe("tables", () => {
  test("the outer pipes are optional", () => {
    const t = only("a | b\n--- | ---\n1 | 2", "table");
    expect(t.head).toEqual(["a", "b"]);
    expect(t.rows).toEqual([["1", "2"]]);
  });

  test.each([
    ["a head and alignment of different widths", "| a | b |\n|---|"],
    ["an alignment row with other characters", "| a | b |\n|-x-|---|"],
    ["a head with no line under it", "| a | b |"],
    ["an alignment row without a dash", "| a |\n|:|"],
  ])("%s is not a table", (_, text) => {
    expect(kinds(text)).not.toContain("table");
  });
});

describe("input that is not well formed", () => {
  test("a message cut off in the middle of any block still parses", () => {
    const whole =
      "# H\n\n- [x] a\n  - b\n\n> q\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```js\ncode\n```\n---\nend";
    for (let i = 0; i <= whole.length; i++) expect(() => blocks(whole.slice(0, i))).not.toThrow();
  });

  test("one very long line of marks does not hang", () => {
    for (const ch of ["-", "*", "_", "#", "|", "`", " -"]) {
      expect(() => blocks(ch.repeat(4000))).not.toThrow();
    }
  });
});
