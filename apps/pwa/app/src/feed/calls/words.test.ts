import { describe, expect, test } from "vitest";
import { item, toolItem } from "../../test/feedItems.ts";
import { type Entry, fold } from "./group.ts";
import { changedOf, failureOf, lineWords, objectOf, shown, summary, tense, titleOf } from "./words.ts";

const cmd = (command: string, over: Parameters<typeof toolItem>[0] = {}) =>
  toolItem({ native: "Bash", category: "execute", input: JSON.stringify({ command }), ...over });
const edit = (name: string) => toolItem({ native: "Edit", category: "edit", title: `Edit ${name}` });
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
  test("one step is its title, more are counted in the chat and summed up in a thread", () => {
    expect(lineWords(entries(edit("a.ts")), idle, true)?.words).toBe("Edited a.ts");
    const three = entries(edit("a"), edit("b"), cmd("x"));
    expect(lineWords(three, idle, true)?.words).toBe("Ran 3 steps");
    expect(lineWords(three, idle, false)?.words).toBe("Edited 2 files, ran 1 command");
  });

  test("failed calls are counted, and a call that still runs is not in the line yet", () => {
    const bad = cmd("x", { exitCode: 1 });
    expect(lineWords(entries(bad), idle, true)?.failed).toBe("failed");
    const row = entries(bad, toolItem({ status: "failed" }), cmd("y", { status: "in_progress" }));
    expect(lineWords(row, live, true)).toEqual({ words: "Ran 2 steps", failed: "2 failed" });
    expect(lineWords(entries(cmd("y", { status: "in_progress" })), live, true)).toBeNull();
  });

  test("thoughts alone say how long they took together", () => {
    const a = { ...item("thought", { text: "a" }), tsMs: 0 };
    const b = { ...item("thought", { text: "b" }), tsMs: 4000 };
    const end = { ...item("agent", { text: "so" }), tsMs: 6000 };
    const row = fold([a, b, end], true)[0];
    expect(row?.type === "calls" && lineWords(row.entries, idle, false)?.words).toBe("Thought for 6 s");
  });

  test("a thought still open draws no line while the turn runs, and one second once it ended", () => {
    const es = entries({ ...item("thought", { text: "a" }), tsMs: 0 });
    expect(lineWords(es, live, false)).toBeNull();
    expect(shown(es, live)).toHaveLength(0);
    expect(lineWords(es, idle, false)?.words).toBe("Thought for 1 s");
  });
});

describe("a call's facts", () => {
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

  test("the lines it changed, and why it failed", () => {
    const diff = "-old\n+new\n+more";
    const edited = toolItem({ content: [{ type: "diff", text: "", path: "a", diff }] });
    expect(changedOf([edited])).toBe("+2 −1");
    expect(changedOf([edited, edited])).toBe("+4 −2");
    expect(changedOf([cmd("x")])).toBe("");
    expect(failureOf(cmd("x", { exitCode: 1, output: "2 failed, 10 passed" }))).toBe("2 failed");
    expect(failureOf(cmd("x", { exitCode: 3 }))).toBe("Failed");
    expect(failureOf(toolItem({ status: "failed" }))).toBe("Failed");
    expect(failureOf(cmd("x", { output: "0 failed" }))).toBe("");
  });
});
