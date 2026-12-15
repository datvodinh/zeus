import type { StepRowVm } from "@app/client";
import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { item, toolItem } from "../../test/feedItems.ts";
import { wrapper } from "../../test/render.tsx";
import { stepRow, stepsView } from "../../test/vm.ts";
import { type CallsAt, CallsLine } from "./CallsLine.tsx";
import { type CallsRow, fold } from "./group.ts";

const cmd = (command: string, over: Parameters<typeof toolItem>[0] = {}) =>
  toolItem({ native: "Bash", category: "execute", input: JSON.stringify({ command }), ...over });
const diff = (path: string, body: string) => ({ type: "diff", text: "", path, diff: body });

function show(
  items: Parameters<typeof fold>[0],
  over: Partial<CallsAt> & { wide?: boolean; client?: FakeClient } = {},
) {
  const { wide = true, client = new FakeClient(), ...at } = over;
  const { Wrap } = wrapper({ client, wide });
  const row = fold(items, true)[0] as CallsRow;
  render(
    <>
      <CallsLine row={row} at={{ thread: "t1", live: { inTurn: false, blocked: false }, ...at }} />
      <button type="button">elsewhere</button>
    </>,
    { wrapper: Wrap },
  );
  return userEvent.setup();
}

const line = () => screen.getByTestId("calls-line");
const panel = () => screen.getByTestId("calls-panel");
const rows = () => screen.getAllByTestId("call-row");
const title = () => screen.getByTestId("calls-title").textContent;
const on = () => rows().findIndex((r) => r.className.includes("on"));

const fix = () => [
  toolItem({
    id: "r1",
    category: "read",
    title: "Read CheckoutForm.tsx",
    input: '{"file_path":"src/CheckoutForm.tsx"}',
  }),
  toolItem({
    id: "e1",
    category: "edit",
    title: "Edit useSubmit.ts",
    content: [
      diff("src/useSubmit.ts", "-await validate(cart)\n+sending.current = true\n+await validate(cart)"),
    ],
  }),
  cmd("pnpm vitest run", {
    id: "x1",
    title: "Run the checkout tests",
    output: "RUN v2\n1 failed | 11 passed",
    exitCode: 1,
  }),
];

describe("on a wide window", () => {
  test("the line opens its calls in a popover beside it, and a second click closes it", async () => {
    const user = show(fix());
    expect(line().getAttribute("aria-expanded")).toBe("false");
    await user.click(line());
    expect(panel().dataset.place).toBe("popover");
    expect(line().getAttribute("aria-expanded")).toBe("true");
    expect(title()).toBe("Read 1 file, edited 1 file, ran 1 command");
    expect(screen.getByTestId("calls-sub").textContent).toContain("1 failed");
    expect(rows().map((r) => r.querySelector(".t")?.textContent)).toEqual([
      "Read CheckoutForm.tsx",
      "Edited useSubmit.ts",
      "Ran the checkout tests",
    ]);
    expect(rows().map((r) => r.querySelector(".sub")?.textContent)).toEqual([
      "src/CheckoutForm.tsx",
      "src/useSubmit.ts",
      "pnpm vitest run",
    ]);
    expect(rows().map((r) => r.querySelector(".m")?.textContent)).toEqual(["", "+2 −1", "1 failed"]);
    await user.click(line());
    expect(screen.queryByTestId("calls-panel")).toBeNull();
  });

  test("a row opens the call's page: its command with Copy and what it printed; Back returns to the list", async () => {
    const user = show(fix());
    await user.click(line());
    await user.click(rows()[2] as HTMLElement);
    expect(title()).toBe("Ran the checkout tests");
    expect(screen.getByTestId("calls-sub").textContent).toContain("Failed · exit 1");
    expect(screen.getByTestId("call-command").textContent).toBe("pnpm vitest run");
    expect(screen.getByTestId("call-output").textContent).toBe("RUN v21 failed | 11 passed");
    expect(within(screen.getByTestId("call-page")).getByText("2 lines")).toBeTruthy();
    await user.click(within(screen.getByTestId("call-page")).getByRole("button", { name: "Copy" }));
    expect(await navigator.clipboard.readText()).toBe("pnpm vitest run");
    await user.click(screen.getByTestId("calls-back"));
    expect(screen.getByTestId("calls-list")).toBeTruthy();
    expect(rows()[2]?.className).toContain("on");
  });

  test("an edit's page is its diff: the path, the lines it added and removed", async () => {
    const user = show(fix());
    await user.click(line());
    await user.click(rows()[1] as HTMLElement);
    const page = screen.getByTestId("call-page");
    expect(page.querySelector(".pth")?.textContent).toBe("src/useSubmit.ts");
    expect(within(page).getByText("+2 −1")).toBeTruthy();
    const lines = [...screen.getByTestId("call-diff").querySelectorAll(".dr")];
    expect(lines.map((l) => l.className)).toEqual(["dr del", "dr add", "dr add"]);
    expect(lines[0]?.textContent).toBe("−await validate(cart)");
  });

  test("a read's page puts the tool's line numbers in the gutter and says which lines", async () => {
    const read = toolItem({
      category: "read",
      title: "Read orders.ts",
      input: '{"file_path":"src/api/orders.ts"}',
      output: "    28→const ORDERS = 1\n    29→\n    30→export {}",
    });
    const user = show([read]);
    await user.click(line());
    const lines = [...screen.getByTestId("call-file").querySelectorAll(".dr")];
    expect(lines.map((l) => l.querySelector(".ln")?.textContent)).toEqual(["28", "29", "30"]);
    expect(lines[0]?.textContent).toBe("28const ORDERS = 1");
    expect(within(screen.getByTestId("call-page")).getByText("Lines 28–30")).toBeTruthy();
  });

  test("a line of one call opens straight to its page, with no Back", async () => {
    const user = show([cmd("ls", { title: "List files", output: "a\nb" })]);
    await user.click(line());
    expect(title()).toBe("Listed files");
    expect(screen.getByTestId("call-page")).toBeTruthy();
    expect(screen.queryByTestId("calls-back")).toBeNull();
  });

  test("a thought is a row and a page of its own words", async () => {
    const thought = { ...item("thought", { text: "Two charges means two requests." }), tsMs: 1000 };
    const user = show([thought, { ...cmd("ls"), tsMs: 5000 }]);
    await user.click(line());
    expect(rows()[0]?.dataset.kind).toBe("thought");
    expect(rows()[0]?.querySelector(".t")?.textContent).toBe("Thought for 4s");
    await user.click(rows()[0] as HTMLElement);
    expect(screen.getByTestId("call-page").textContent).toBe("Two charges means two requests.");
  });

  test("a host the call reached is a note on its page", async () => {
    const host = {
      ...item("quiet", { text: "Reached registry.npmjs.org" }),
      id: "host:t1:registry.npmjs.org",
    };
    const user = show([cmd("pnpm i", { title: "Install it" }), host]);
    await user.click(line());
    expect(screen.getByTestId("call-host").textContent).toBe("Reached registry.npmjs.org");
  });

  test("the arrow keys move through the list, Return opens, left goes back and Escape closes", async () => {
    const user = show(fix());
    await user.click(line());
    expect(on()).toBe(-1);
    await user.keyboard("{ArrowDown}");
    expect(on()).toBe(0);
    await user.keyboard("{ArrowUp}");
    expect(on()).toBe(2);
    await user.keyboard("{ArrowDown}{ArrowDown}");
    expect(on()).toBe(1);
    await user.keyboard("{Enter}");
    expect(title()).toBe("Edited useSubmit.ts");
    await user.keyboard("{ArrowLeft}");
    expect(on()).toBe(1);
    await user.keyboard("{ArrowRight}");
    expect(screen.getByTestId("call-diff")).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByTestId("calls-panel")).toBeNull();
  });

  test("a line opened from the keyboard starts on its first row", () => {
    show(fix());
    fireEvent.click(line(), { detail: 0 });
    expect(rows()[0]?.className).toContain("on");
  });

  test("a click anywhere else closes it", async () => {
    const user = show(fix());
    await user.click(line());
    await user.click(screen.getByRole("button", { name: "elsewhere" }));
    expect(screen.queryByTestId("calls-panel")).toBeNull();
  });

  test("a running call counts its time on its row and on its page, and its output waits on a cursor", async () => {
    vi.useFakeTimers({ now: 65_000, shouldAdvanceTime: true });
    const run = {
      ...cmd("pnpm test", { id: "x2", title: "Run the tests", status: "in_progress", output: "RUN" }),
      tsMs: 0,
    };
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    show([toolItem({ category: "read", title: "Read a.ts" }), run], {
      live: { inTurn: true, blocked: false },
    });
    await user.click(line());
    expect(title()).toBe("Read 1 file, ran 1 command");
    expect(screen.getByTestId("calls-sub").textContent).toContain("Running");
    expect(rows()[1]?.querySelector(".t")?.textContent).toBe("Running the tests");
    expect(rows()[1]?.querySelector(".m")?.textContent).toBe("1:05");
    await user.click(rows()[1] as HTMLElement);
    expect(screen.getByTestId("calls-sub").textContent).toBe("Running · 1:05");
    expect(screen.getByTestId("call-output").querySelector(".ccur")).not.toBeNull();
    vi.useRealTimers();
  });

  test("a step the call made gives its page how long it took", async () => {
    const client = new FakeClient();
    client.steps.set("t1", stepsView({ rows: [stepRow({ kind: "tool", call: "x1", atMs: 4200 })] }));
    const user = show([{ ...cmd("pnpm test", { id: "x1", title: "Run the tests" }), tsMs: 0 }], { client });
    await user.click(line());
    expect(screen.getByTestId("calls-sub").textContent).toContain("4.2 s");
  });

  test("a computer step's row shows the screen as it was instead of a page, and the popover closes", async () => {
    const client = new FakeClient();
    const step = stepRow({ index: 3, call: "c1", label: "Click (300, 230)" });
    client.steps.set("t1", stepsView({ rows: [step] }));
    const onLook = vi.fn<(s: StepRowVm) => void>();
    const click = toolItem({
      id: "c1",
      native: "mcp__agent__computer_click",
      category: "computer",
      title: "Click at 300, 230",
    });
    const look = toolItem({
      id: "c0",
      native: "mcp__agent__computer_screenshot",
      category: "computer",
      title: "Look at the screen",
    });
    const user = show([look, click], { client, onLook });
    await user.click(line());
    expect(rows()[1]?.querySelector(".t")?.textContent).toBe("Clicked (300, 230)");
    await user.click(rows()[1] as HTMLElement);
    expect(onLook).toHaveBeenCalledWith(step);
    expect(screen.queryByTestId("calls-panel")).toBeNull();
  });
});

describe("on a narrow window", () => {
  test("the line opens a sheet with Close; its handle grows it, and the dim behind closes it", async () => {
    const user = show(fix(), { wide: false });
    await user.click(line());
    expect(panel().dataset.place).toBe("sheet");
    expect(panel().className).toBe("csheet");
    await user.click(screen.getByTestId("calls-grab"));
    expect(panel().className).toBe("csheet lg");
    await user.click(rows()[0] as HTMLElement);
    expect(screen.getByTestId("calls-back")).toBeTruthy();
    await user.click(screen.getByTestId("calls-close"));
    expect(screen.queryByTestId("calls-panel")).toBeNull();
    await user.click(line());
    await user.click(screen.getByTestId("calls-dim"));
    expect(screen.queryByTestId("calls-panel")).toBeNull();
  });

  test("a drag up on the handle grows the sheet; a drag down shrinks it, then closes it", async () => {
    const user = show(fix(), { wide: false });
    await user.click(line());
    const grab = screen.getByTestId("calls-grab");
    const drag = (from: number, to: number) => {
      fireEvent.pointerDown(grab, { clientY: from });
      fireEvent.pointerUp(grab, { clientY: to });
    };
    drag(400, 300);
    expect(panel().className).toBe("csheet lg");
    drag(100, 200);
    expect(panel().className).toBe("csheet");
    drag(400, 500);
    expect(screen.queryByTestId("calls-panel")).toBeNull();
  });
});
