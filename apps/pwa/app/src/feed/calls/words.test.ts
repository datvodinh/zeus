import { describe, expect, test } from "vitest";
import { item, toolItem } from "../../test/feedItems.ts";
import { type Entry, fold } from "./group.ts";
import {
  clockOf,
  durationOf,
  failed,
  lineWords,
  objectOf,
  resultOf,
  shown,
  span,
  summary,
  tense,
  titleOf,
} from "./words.ts";

const cmd = (command: string, over: Parameters<typeof toolItem>[0] = {}) =>
  toolItem({ native: "Bash", category: "execute", input: JSON.stringify({ command }), ...over });
const read = (name: string) => toolItem({ native: "Read", category: "read", title: `Read ${name}` });
const edit = (name: string) => toolItem({ native: "Edit", category: "edit", title: `Edit ${name}` });
const grep = () => toolItem({ native: "Grep", category: "search", title: "Search for onPay" });
const entries = (...items: Parameters<typeof fold>[0]): Entry[] => {
  const row = fold(items, true)[0];
  return row?.type === "calls" ? row.entries : [];
};
const live = { inTurn: true, blocked: false };
const idle = { inTurn: false, blocked: false };

describe("a call's title in the past and as it runs", () => {
  test.each([
    ["Run the checkout tests", "Ran the checkout tests", "Running the checkout tests"],
    ["Read CheckoutForm.tsx", "Read CheckoutForm.tsx", "Reading CheckoutForm.tsx"],
    ["Edit CheckoutForm.tsx", "Edited CheckoutForm.tsx", "Editing CheckoutForm.tsx"],
    ["Write useSubmit.ts", "Wrote useSubmit.ts", "Writing useSubmit.ts"],
    ["Search for onPay", "Searched for onPay", "Searching for onPay"],
    ["Find *.test.ts", "Found *.test.ts", "Finding *.test.ts"],
    ["Fetch example.com", "Fetched example.com", "Fetching example.com"],
    ["Look at the screen", "Looked at the screen", "Looking at the screen"],
    ["Click at 300, 230", "Clicked at 300, 230", "Clicking at 300, 230"],
    ["Type hello", "Typed hello", "Typing hello"],
  ])("%s", (title, past, present) => {
    expect(tense(title, false)).toBe(past);
    expect(tense(title, true)).toBe(present);
  });

  test("a title that starts with any other word stays as written", () => {
    expect(tense("pnpm vitest run", false)).toBe("pnpm vitest run");
    expect(tense("Runner setup", true)).toBe("Runner setup");
    expect(tense("", false)).toBe("");
  });

  test("a call without a title is its verb and what it acted on", () => {
    expect(titleOf(cmd("ls -la"), false)).toBe("Ran ls -la");
    expect(titleOf(cmd("ls -la"), true)).toBe("Running ls -la");
    const t = toolItem({
      native: "Read",
      category: "read",
      content: [{ type: "text", text: "", path: "src/a/main.ts", diff: "" }],
    });
    expect(titleOf(t, false)).toBe("Read main.ts");
  });
});

describe("what a group did, in counts", () => {
  test("kinds are counted in the order they first appear", () => {
    expect(summary([grep(), read("a"), read("b")])).toBe("Searched the code, read 2 files");
    expect(summary([edit("a"), edit("b"), edit("c"), cmd("x")])).toBe("Edited 3 files, ran 1 command");
    expect(summary([cmd("a"), cmd("b")])).toBe("Ran 2 commands");
    expect(summary([grep(), grep()])).toBe("Searched the code 2 times");
  });

  test("pages, other tools and computer actions have their own words", () => {
    const click = toolItem({ native: "mcp__agent__computer_click", category: "computer" });
    const type = toolItem({ native: "mcp__agent__computer_type", category: "computer" });
    const look = toolItem({ native: "mcp__agent__computer_screenshot", category: "computer" });
    expect(summary([look, click, click, type])).toBe("Looked at the screen, clicked 2 times, typed 1 time");
    expect(
      summary([
        toolItem({ category: "fetch" }),
        toolItem({ category: "mcp" }),
        toolItem({ category: "mcp" }),
      ]),
    ).toBe("Fetched 1 page, used 2 tools");
    expect(
      summary([toolItem({ category: "other", native: "X" }), toolItem({ category: "", native: "Y" })]),
    ).toBe("Did 2 steps");
  });
});

describe("the line", () => {
  test("one call is its title in the past", () => {
    expect(lineWords(entries(cmd("x", { title: "Run the checkout tests" })), idle)).toEqual({
      words: "Ran the checkout tests",
      running: false,
      failed: "",
    });
  });

  test("several calls are counted", () => {
    expect(lineWords(entries(grep(), read("a"), read("b")), idle)?.words).toBe(
      "Searched the code, read 2 files",
    );
  });

  test("a running call names itself as it runs, with the dots", () => {
    const l = lineWords(
      entries(read("a"), cmd("x", { title: "Run the checkout tests", status: "in_progress" })),
      live,
    );
    expect(l).toEqual({ words: "Running the checkout tests", running: true, failed: "" });
  });

  test("a call the thread waits on you for is held: its words, no dots", () => {
    const l = lineWords(entries(cmd("x", { title: "Run it", status: "pending" })), {
      inTurn: true,
      blocked: true,
    });
    expect(l).toEqual({ words: "Running it", running: false, failed: "" });
  });

  test("a call left running by a turn that ended reads as done", () => {
    const l = lineWords(entries(cmd("x", { title: "Run it", status: "in_progress" })), idle);
    expect(l).toEqual({ words: "Ran it", running: false, failed: "" });
  });

  test("failed calls are counted in red, also while another runs", () => {
    const bad = cmd("x", { exitCode: 1 });
    expect(lineWords(entries(edit("a"), bad), idle)?.failed).toBe("1 failed");
    expect(
      lineWords(entries(bad, toolItem({ status: "failed" }), cmd("y", { status: "in_progress" })), live),
    ).toMatchObject({
      running: true,
      failed: "2 failed",
    });
  });

  test("thoughts alone say how long they took together", () => {
    const a = { ...item("thought", { text: "a" }), tsMs: 0 };
    const b = { ...item("thought", { text: "b" }), tsMs: 4000 };
    const end = { ...item("agent", { text: "so" }), tsMs: 6000 };
    const row = fold([a, b, end], true)[0];
    expect(row?.type === "calls" && lineWords(row.entries, idle)?.words).toBe("Thought for 6s");
  });

  test("a thought still open draws no line while the turn runs, and one second once it ended", () => {
    const es = entries({ ...item("thought", { text: "a" }), tsMs: 0 });
    expect(lineWords(es, live)).toBeNull();
    expect(shown(es, live)).toHaveLength(0);
    expect(lineWords(es, idle)?.words).toBe("Thought for 1s");
  });
});

describe("a call's facts", () => {
  test("a command failed when it exited with a code; any call when its status says so", () => {
    expect(failed(cmd("x", { exitCode: 2 }))).toBe(true);
    expect(failed(cmd("x", { exitCode: 2, status: "in_progress" }))).toBe(false);
    expect(failed(toolItem({ status: "failed" }))).toBe(true);
    expect(failed(toolItem({ exitCode: 3 }))).toBe(false);
  });

  test("what it acted on: the command, the path, the pattern or the address", () => {
    expect(objectOf(cmd("pnpm test"))).toBe("pnpm test");
    expect(objectOf(toolItem({ category: "read", input: '{"file_path":"/work/src/a.ts"}' }))).toBe(
      "/work/src/a.ts",
    );
    expect(
      objectOf(
        toolItem({ category: "edit", content: [{ type: "diff", text: "", path: "src/b.ts", diff: "+x" }] }),
      ),
    ).toBe("src/b.ts");
    expect(objectOf(toolItem({ category: "search", input: '{"pattern":"onPay"}' }))).toBe("onPay");
    expect(objectOf(toolItem({ category: "fetch", input: '{"url":"https://example.com/a"}' }))).toBe(
      "https://example.com/a",
    );
    expect(objectOf(toolItem({ category: "mcp", input: "{not json" }))).toBe("");
  });

  test("its result in a word: the lines it changed, the tests it counted, its exit code", () => {
    expect(
      resultOf(toolItem({ content: [{ type: "diff", text: "", path: "a", diff: "-old\n+new\n+more" }] })),
    ).toBe("+2 −1");
    expect(resultOf(cmd("x", { output: "2 failed, 10 passed" }))).toBe("2 failed");
    expect(resultOf(cmd("x", { output: "12 passed in 3s" }))).toBe("12 passed");
    expect(resultOf(cmd("x", { exitCode: 3 }))).toBe("exit 3");
    expect(resultOf(toolItem({ status: "failed" }))).toBe("failed");
    expect(resultOf(cmd("x"))).toBe("");
  });

  test("times as the page writes them", () => {
    expect(span(400)).toBe("1s");
    expect(span(14_000)).toBe("14s");
    expect(span(372_000)).toBe("6m 12s");
    expect(span(3_840_000)).toBe("1h 4m");
    expect(durationOf(300)).toBe("300 ms");
    expect(durationOf(4200)).toBe("4.2 s");
    expect(durationOf(72_000)).toBe("1m 12s");
    expect(clockOf(2000)).toBe("0:02");
    expect(clockOf(65_000)).toBe("1:05");
  });
});
