import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test } from "vitest";
import { toolItem } from "../test/feedItems.ts";
import { ToolGroup } from "./Tools.tsx";

const cmd = (command: string, over: Parameters<typeof toolItem>[0] = {}) =>
  toolItem({ native: "Bash", input: JSON.stringify({ command }), ...over });
const diff = (path: string, body: string) => ({ type: "diff", text: "", path, diff: body });
const row = () => screen.getByTestId("tool");

test("no tools draw nothing", () => {
  const { container } = render(<ToolGroup tools={[]} />);
  expect(container.innerHTML).toBe("");
});

describe("the folded row", () => {
  test("one command shows the command itself, in mono", () => {
    render(<ToolGroup tools={[cmd("npm test", { title: "Run the tests" })]} />);
    expect(row().querySelector(".mono")?.textContent).toBe("npm test");
  });

  test.each([
    ["by category", { category: "execute", native: "run" }],
    ["by the name shell", { native: "shell" }],
  ])("a command is known %s", (_, over) => {
    render(<ToolGroup tools={[toolItem({ input: '{"command":"ls"}', ...over })]} />);
    expect(row().textContent).toContain("ls");
  });

  test.each([
    ["input that is not JSON", "{not json"],
    ["input without a command", '{"cmd":"x"}'],
    ["empty input", ""],
  ])("a command with %s falls back to its title", (_, input) => {
    render(<ToolGroup tools={[toolItem({ native: "Bash", title: "Run it", input })]} />);
    expect(row().textContent).toContain("Run it");
  });

  test("another tool shows its title, or its own name when it has none", () => {
    const { unmount } = render(<ToolGroup tools={[toolItem({ native: "Read", title: "Read main.ts" })]} />);
    expect(row().textContent).toContain("Read main.ts");
    unmount();
    render(<ToolGroup tools={[toolItem({ native: "Grep" })]} />);
    expect(row().textContent).toContain("Grep");
  });

  test("several commands count as commands and show the last one, cut to 40 characters", () => {
    const long = "x".repeat(60);
    render(<ToolGroup tools={[cmd("a"), cmd("b"), cmd(long)]} />);
    expect(row().textContent).toContain("Ran 3 commands");
    expect(row().querySelector(".mono")?.textContent).toBe("x".repeat(40));
  });

  test("a mix of tools counts as tools", () => {
    render(<ToolGroup tools={[cmd("a"), toolItem({ title: "Read" })]} />);
    expect(row().textContent).toContain("Used 2 tools");
  });
});

const result = (t: ReturnType<typeof toolItem>) => {
  render(<ToolGroup tools={[t]} />);
  return row().querySelector(".t-c1");
};

describe("the result word", () => {
  test.each([["pending"], ["in_progress"]])("a %s tool is Running", (status) => {
    expect(result(cmd("x", { status }))?.textContent).toBe("Running");
  });

  test("an edit shows the lines it added and removed, not counting the file headers", () => {
    const t = toolItem({
      content: [diff("a.ts", "--- a/a.ts\n+++ b/a.ts\n@@ -1 +1 @@\n-old\n+new\n+more\n same")],
    });
    expect(result(t)?.textContent).toBe("+2 −1");
  });

  test.each([
    ["12 passed in 3s", "12 passed", "l2"],
    ["2 failed, 10 passed", "2 failed", "red"],
  ])("a test run that printed %j reads %j", (output, want, cls) => {
    const el = result(cmd("npm test", { output }));
    expect(el?.textContent).toBe(want);
    expect(el?.classList.contains(cls)).toBe(true);
  });

  test("a command's output is read from its content when it has no output", () => {
    const t = cmd("npm test", { content: [{ type: "text", text: "3 passed", path: "", diff: "" }] });
    expect(result(t)?.textContent).toBe("3 passed");
  });

  test("a command that exits non-zero shows its exit code in red", () => {
    const el = result(cmd("false", { exitCode: 2 }));
    expect(el?.textContent).toBe("exit 2");
    expect(el?.classList.contains("red")).toBe(true);
  });

  test("a failed command or tool says failed; a clean one says nothing", () => {
    expect(result(cmd("x", { status: "failed" }))?.textContent).toBe("failed");
  });

  test("a failed tool that is not a command says failed", () => {
    expect(result(toolItem({ status: "failed" }))?.textContent).toBe("failed");
  });

  test("a clean command and a clean tool show no result", () => {
    expect(result(cmd("true"))).toBeNull();
  });
});

describe("opened", () => {
  test("a click opens the output and another closes it", async () => {
    render(<ToolGroup tools={[cmd("ls", { output: "a\nb\n" })]} />);
    expect(row().getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByTestId("tool-body")).toBeNull();
    await userEvent.click(row());
    expect(row().getAttribute("aria-expanded")).toBe("true");
    const lines = [...screen.getByTestId("code-block").querySelectorAll(".ln")].map((l) => l.textContent);
    expect(lines).toEqual(["a", "b"]);
    await userEvent.click(row());
    expect(screen.queryByTestId("tool-body")).toBeNull();
  });

  test("only the last 200 lines of a long output are shown", async () => {
    const output = Array.from({ length: 500 }, (_, i) => `line ${i}`).join("\n");
    render(<ToolGroup tools={[cmd("x", { output })]} />);
    await userEvent.click(row());
    const lines = screen.getByTestId("code-block").querySelectorAll(".ln");
    expect(lines).toHaveLength(200);
    expect(lines[0]?.textContent).toBe("line 300");
  });

  test("a tool with no output opens to an empty body", async () => {
    render(<ToolGroup tools={[cmd("true", { output: "  \n" })]} />);
    await userEvent.click(row());
    expect(screen.getByTestId("tool-body").children).toHaveLength(0);
  });

  test("an edit opens to its diff, with added and removed lines marked and the headers left out", async () => {
    const t = toolItem({
      output: "ignored when there is a diff",
      content: [diff("src/a.ts", "--- a\n+++ b\n@@ -1 +1 @@\n-old\n+new\n same")],
    });
    render(<ToolGroup tools={[t]} />);
    await userEvent.click(row());
    const block = screen.getByTestId("code-block");
    expect(block.querySelector(".hd")?.textContent).toBe("src/a.ts+1 −1");
    const lines = [...block.querySelectorAll(".ln")];
    expect(lines.map((l) => [l.textContent, l.className])).toEqual([
      [" old", "ln del"],
      [" new", "ln add"],
      [" same", "ln"],
    ]);
    expect(screen.getAllByTestId("code-block")).toHaveLength(1);
  });

  test("several tools open to one body each, headed by its own title and result", async () => {
    render(<ToolGroup tools={[cmd("npm test", { output: "1 failed" }), toolItem({ title: "Read a.ts" })]} />);
    await userEvent.click(row());
    const bodies = screen.getAllByTestId("tool-body");
    expect(bodies).toHaveLength(2);
    expect(bodies[0]?.querySelector(".tool")?.textContent).toBe("npm test1 failed");
    expect(bodies[1]?.querySelector(".tool")?.textContent).toBe("Read a.ts");
  });
});
