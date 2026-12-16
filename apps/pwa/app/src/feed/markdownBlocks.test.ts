import { describe, expect, test } from "vitest";
import { type Block, blocks } from "./markdownBlocks.ts";

const kinds = (text: string) => blocks(text).map((b) => b.kind);
const only = <K extends Block["kind"]>(text: string, kind: K): Extract<Block, { kind: K }> => {
  const all = blocks(text);
  expect(all.map((b) => b.kind)).toEqual([kind]);
  return all[0] as Extract<Block, { kind: K }>;
};

describe("paragraphs", () => {
  test("empty and blank text give no blocks", () => {
    expect(blocks("")).toEqual([]);
    expect(blocks("\n  \n\t\n")).toEqual([]);
  });

  test("lines without an empty line between them are one paragraph, trimmed", () => {
    expect(blocks("  one  \ntwo")).toEqual([{ kind: "para", text: "one\ntwo" }]);
  });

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

  test("a heading ends the paragraph above it", () => {
    expect(kinds("words\n# Title\nmore")).toEqual(["para", "heading", "para"]);
  });
});

describe("code", () => {
  test("a fenced block keeps its lines as typed, with its language", () => {
    expect(blocks("```ts\n  const a = 1;\n\n# not a heading\n```")).toEqual([
      { kind: "code", lang: "ts", text: "  const a = 1;\n\n# not a heading" },
    ]);
  });

  test("tildes fence too, and a backtick line inside does not close them", () => {
    expect(blocks("~~~\n```\ninner\n~~~")).toEqual([{ kind: "code", lang: "", text: "```\ninner" }]);
  });

  test("a fence still open at the end (text arriving) runs to the end", () => {
    expect(blocks("before\n```sh\nnpm test\n- not a list")).toEqual([
      { kind: "para", text: "before" },
      { kind: "code", lang: "sh", text: "npm test\n- not a list" },
    ]);
  });

  test("a fence that opens on the last line is an empty block", () => {
    expect(blocks("```")).toEqual([{ kind: "code", lang: "", text: "" }]);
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

  test("a quote inside a quote nests", () => {
    const q = only("> outer\n> > inner", "quote");
    expect(q.blocks).toEqual([
      { kind: "para", text: "outer" },
      { kind: "quote", blocks: [{ kind: "para", text: "inner" }] },
    ]);
  });

  test("the quote ends at the first line that is not quoted", () => {
    expect(kinds("> quoted\nplain")).toEqual(["quote", "para"]);
  });

  test("a lone > is an empty quote", () => {
    expect(blocks(">")).toEqual([{ kind: "quote", blocks: [] }]);
  });

  test("deeply nested quotes do not overflow", () => {
    expect(() => blocks(`${">".repeat(2000)} deep`)).not.toThrow();
  });
});

describe("lists", () => {
  test("bullets of any mark are one list of dots", () => {
    const l = only("- a\n* b\n+ c", "list");
    expect(l.items).toEqual([
      { level: 0, marker: "•", text: "a", check: undefined },
      { level: 0, marker: "•", text: "b", check: undefined },
      { level: 0, marker: "•", text: "c", check: undefined },
    ]);
  });

  test("numbers keep their number and always end in a dot", () => {
    const l = only("1. one\n2) two\n10. ten", "list");
    expect(l.items.map((i) => i.marker)).toEqual(["1.", "2.", "10."]);
  });

  test("a number of more than three digits is not a list", () => {
    expect(kinds("2024. A year")).toEqual(["para"]);
  });

  test("a mark without a space after it is not a list", () => {
    expect(kinds("-word")).toEqual(["para"]);
    expect(kinds("1.word")).toEqual(["para"]);
  });

  test("tasks are done or not, and lose their box from the text", () => {
    const l = only("- [ ] todo\n- [x] done\n- [X] also\n- [y] not a task", "list");
    expect(l.items.map((i) => [i.text, i.check])).toEqual([
      ["todo", false],
      ["done", true],
      ["also", true],
      ["[y] not a task", undefined],
    ]);
  });

  test("two spaces of indent are one level, a tab counts as four, and depth stops at 3", () => {
    const l = only("- a\n  - b\n    - c\n\t- tab\n              - far", "list");
    expect(l.items.map((i) => i.level)).toEqual([0, 1, 2, 2, 3]);
  });

  test("a list that starts indented is moved back to level 0", () => {
    const l = only("    - a\n      - b", "list");
    expect(l.items.map((i) => i.level)).toEqual([0, 1]);
  });

  test("a line indented under an item goes on with it", () => {
    const l = only("- first\n  continues here\n- second", "list");
    expect(l.items.map((i) => i.text)).toEqual(["first continues here", "second"]);
  });

  test("one empty line between items keeps the list; text after an empty line ends it", () => {
    expect(only("- a\n\n- b", "list").items).toHaveLength(2);
    expect(kinds("- a\n\nwords")).toEqual(["list", "para"]);
    expect(kinds("- a\n\n\n- b")).toEqual(["list", "list"]);
  });

  test("a line that is not indented ends the list", () => {
    expect(kinds("- a\nwords")).toEqual(["list", "para"]);
  });
});

describe("tables", () => {
  test("a head, an alignment row and rows", () => {
    expect(blocks("| Name | Count | Note |\n|:--|--:|:-:|\n| a | 1 | x |")).toEqual([
      {
        kind: "table",
        head: ["Name", "Count", "Note"],
        align: ["left", "right", "center"],
        rows: [["a", "1", "x"]],
      },
    ]);
  });

  test("the outer pipes are optional", () => {
    const t = only("a | b\n--- | ---\n1 | 2", "table");
    expect(t.head).toEqual(["a", "b"]);
    expect(t.rows).toEqual([["1", "2"]]);
  });

  test("short rows are filled and long rows are cut to the head's width", () => {
    const t = only("| a | b |\n|---|---|\n| 1 |\n| 1 | 2 | 3 |", "table");
    expect(t.rows).toEqual([
      ["1", ""],
      ["1", "2"],
    ]);
  });

  test("an escaped pipe stays in its cell", () => {
    const t = only("| a | b |\n|---|---|\n| x \\| y | z |", "table");
    expect(t.rows).toEqual([["x | y", "z"]]);
  });

  test("a table with no rows yet (still arriving) is a head alone", () => {
    expect(only("| a | b |\n|---|---|", "table").rows).toEqual([]);
  });

  test("the table ends at an empty line or a line without a pipe", () => {
    expect(kinds("| a |\n|---|\n| 1 |\n\nafter")).toEqual(["table", "para"]);
    expect(kinds("| a |\n|---|\n| 1 |\nafter")).toEqual(["table", "para"]);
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
  test("carriage returns are trimmed away with the rest of the white space", () => {
    expect(blocks("# Title\r\n\r\nwords\r\n")).toEqual([
      { kind: "heading", level: 1, text: "Title" },
      { kind: "para", text: "words" },
    ]);
  });

  test("a message cut off in the middle of any block still parses", () => {
    const whole =
      "# H\n\n- [x] a\n  - b\n\n> q\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```js\ncode\n```\n---\nend";
    for (let i = 0; i <= whole.length; i++) expect(() => blocks(whole.slice(0, i))).not.toThrow();
  });

  test("a very large message parses to the end", () => {
    const all = blocks(`${"word ".repeat(20)}\n\n`.repeat(20000));
    expect(all).toHaveLength(20000);
    expect(blocks("- x\n".repeat(50000))).toHaveLength(1);
  });

  test("one very long line of marks does not hang", () => {
    for (const ch of ["-", "*", "_", "#", "|", "`", " -"]) {
      expect(() => blocks(ch.repeat(4000))).not.toThrow();
    }
  });

  test("control characters and lone surrogates come through as text", () => {
    const odd = "a\u0000b\u0001c\ud800";
    expect(blocks(odd)).toEqual([{ kind: "para", text: odd }]);
  });
});

describe("pictures", () => {
  test("a line that is only a picture is its own block when the text is a document's", () => {
    expect(blocks("Before\n![Revenue](charts/rev.png)\nAfter", true)).toEqual([
      { kind: "para", text: "Before" },
      { kind: "image", alt: "Revenue", src: "charts/rev.png", text: "![Revenue](charts/rev.png)" },
      { kind: "para", text: "After" },
    ]);
    expect(only('![A chart](a.png "Title")', "para").text).toBe('![A chart](a.png "Title")');
    expect(blocks('![A chart](a.png "Title")', true)[0]).toMatchObject({ kind: "image", src: "a.png" });
  });

  test("a message's text keeps a picture as words, and a picture inside other words stays words", () => {
    expect(kinds("![x](a.png)")).toEqual(["para"]);
    expect(blocks("see ![x](a.png) here", true)).toEqual([{ kind: "para", text: "see ![x](a.png) here" }]);
  });
});
