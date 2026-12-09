import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { toolItem } from "../../test/feedItems.ts";
import { threadView, threadVm } from "../../test/vm.ts";
import { Mark, type MarkKind, markOf } from "./Mark.tsx";
import { OpenSignIn } from "./OpenSignIn.tsx";
import { stateLine } from "./stateLine.ts";
import { lastTerminal, TerminalFace } from "./TerminalFace.tsx";
import { ThreadTag } from "./ThreadTag.tsx";

describe("markOf", () => {
  test.each([
    [{ state: "working", active: true }, "running"],
    [{ state: "working", active: false }, "none"],
    [{ state: "needs_you" }, "needsYou"],
    [{ state: "done" }, "done"],
    [{ state: "review_ready" }, "done"],
    [{ state: "failed" }, "failed"],
    [{ state: "paused" }, "paused"],
    [{ state: "new_state" }, "none"],
  ] as [Parameters<typeof threadVm>[0], MarkKind][])("a thread that is %o is marked %s", (over, want) => {
    expect(markOf(threadVm(over))).toBe(want);
  });
});

describe("Mark", () => {
  test("no mark draws nothing", () => {
    const { container } = render(<Mark kind="none" />);
    expect(container.firstChild).toBeNull();
  });

  test.each([
    ["running", false],
    ["needsYou", false],
    ["offline", false],
    ["scheduled", true],
    ["done", true],
    ["paused", true],
    ["failed", true],
  ] as [MarkKind, boolean][])("%s is a shape hidden from readers, with an icon: %s", (kind, icon) => {
    const { container } = render(<Mark kind={kind} />);
    const mark = container.querySelector(".mark");
    expect(mark?.className).toBe(`mark mk-${kind}`);
    expect(mark?.getAttribute("aria-hidden")).toBe("true");
    expect(mark?.querySelector("svg") !== null).toBe(icon);
  });
});

describe("stateLine", () => {
  test.each([
    [{ state: "done", scheduleLabel: "Every day at 08:00", latest: "x" }, "Scheduled · Every day at 08:00"],
    [{ state: "review_ready", scheduleLabel: "Mondays" }, "Scheduled · Mondays"],
    [{ state: "working", scheduleLabel: "Mondays", latest: "Reading" }, "Reading"],
    [{ state: "paused", reason: "Out of budget" }, "Paused · Out of budget"],
    [{ state: "paused" }, "Paused"],
    [{ state: "needs_you", reason: "Sign in to Codex", latest: "x" }, "Sign in to Codex"],
    [{ state: "needs_you" }, "Needs you"],
    [{ state: "failed", reason: "The machine went away" }, "The machine went away"],
    [{ state: "failed", latest: "x" }, "Failed"],
    [{ state: "working" }, "Working"],
    [{ state: "review_ready" }, "Review ready"],
    [{ state: "done" }, "Done"],
    [{ state: "done", latest: "Opened a pull request" }, "Opened a pull request"],
    [{ state: "new_state" }, ""],
  ] as [Parameters<typeof threadVm>[0], string][])("%o reads %j", (over, want) => {
    expect(stateLine(threadVm(over))).toBe(want);
  });
});

describe("OpenSignIn", () => {
  test.each([
    [{ state: "needs_you", signIn: "" }],
    [{ state: "working", signIn: "l1" }],
    [{ state: "done", signIn: "l1" }],
  ] as [Parameters<typeof threadVm>[0]][])("is not offered for %o", (over) => {
    render(<OpenSignIn t={threadVm(over)} />);
    expect(screen.queryByTestId("open-sign-in")).toBeNull();
  });

  test("jumps to the sign-in in the Inbox without triggering the row it sits in", async () => {
    const row = vi.fn();
    render(
      <div onClick={row}>
        <OpenSignIn t={threadVm({ state: "needs_you", signIn: "login/a b" })} />
      </div>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Open Sign In" }));
    expect(location.pathname).toBe("/inbox/login%2Fa%20b");
    expect(row).not.toHaveBeenCalled();
  });
});

describe("ThreadTag", () => {
  test("names the thread by its live title, marks one that needs you, and opens it", async () => {
    render(
      <ThreadTag id="t7" title="Old title" thread={threadVm({ title: "New title", state: "needs_you" })} />,
    );
    const tag = screen.getByTestId("thread-tag");
    expect(tag.textContent).toBe("New title");
    expect(tag.className).toBe("ttag needs");
    await userEvent.click(tag);
    expect(location.pathname).toBe("/t/t7");
  });

  test("without the thread it uses the title given; a done thread carries a check", () => {
    const { rerender } = render(<ThreadTag id="t7" title="Old title" />);
    expect(screen.getByTestId("thread-tag").textContent).toBe("Old title");
    expect(screen.getByTestId("thread-tag").querySelector("svg")).toBeNull();
    rerender(<ThreadTag id="t7" title="Old title" thread={threadVm({ state: "done", title: "" })} />);
    expect(screen.getByTestId("thread-tag").textContent).toBe("Old title");
    expect(screen.getByTestId("thread-tag").querySelector("svg")).not.toBeNull();
  });
});

const view = (...items: ReturnType<typeof toolItem>[]) => threadView({ items });

describe("lastTerminal", () => {
  test("no tool run yet is an empty terminal", () => {
    expect(lastTerminal(view())).toEqual({ caption: "", lines: [] });
  });

  test("the newest tool's command and the last seven lines it printed", () => {
    const out = Array.from({ length: 10 }, (_, i) => `line ${i}`).join("\n");
    const t = lastTerminal(
      view(
        toolItem({ title: "old", output: "old" }),
        toolItem({ input: '{"command":"make test"}', output: `${out}\n\n` }),
      ),
    );
    expect(t.caption).toBe("Ran make test");
    expect(t.lines).toEqual(["line 3", "line 4", "line 5", "line 6", "line 7", "line 8", "line 9"]);
  });

  test.each(["pending", "in_progress"])("a tool that is %s reads Running", (status) => {
    expect(lastTerminal(view(toolItem({ status, title: "Build" }))).caption).toBe("Running Build");
  });

  test("the coordinator's own tools are skipped", () => {
    const t = lastTerminal(
      view(toolItem({ title: "ls" }), toolItem({ native: "mcp__agent__reply", title: "Reply" })),
    );
    expect(t.caption).toBe("Ran ls");
  });

  test.each([
    ["input that is not JSON", "{not json"],
    ["JSON without a command", '{"path":"a"}'],
    ["no input", ""],
  ])("with %s the title stands in for the command", (_, input) => {
    expect(lastTerminal(view(toolItem({ title: "Read a.ts", input }))).caption).toBe("Ran Read a.ts");
  });

  test("a very long command is cut to sixty characters", () => {
    const t = lastTerminal(view(toolItem({ input: JSON.stringify({ command: "x".repeat(500) }) })));
    expect(t.caption).toHaveLength(60);
  });

  test("with no output text, the content blocks are the output", () => {
    const content = [
      { type: "text", text: "a", path: "", diff: "" },
      { type: "text", text: "b", path: "", diff: "" },
    ];
    expect(lastTerminal(view(toolItem({ content }))).lines).toEqual(["a", "b"]);
  });
});

describe("TerminalFace", () => {
  const term = { caption: "Ran make", lines: ["one", "two"] };

  test("shows the lines and the caption, with dots only while busy", () => {
    const { rerender } = render(<TerminalFace term={term} />);
    const face = screen.getByTestId("terminal-face");
    expect([...face.querySelectorAll(".term span")].map((s) => s.textContent)).toEqual(["one", "two"]);
    expect(face.querySelector(".cap")?.textContent).toBe("Ran make");
    expect(screen.queryByTestId("face-spin")).toBeNull();
    rerender(<TerminalFace term={term} busy />);
    expect(screen.getByTestId("face-spin")).toBeTruthy();
  });

  test("small leaves the caption out", () => {
    render(<TerminalFace term={term} small />);
    expect(screen.getByTestId("terminal-face").querySelector(".cap")).toBeNull();
  });
});
