import type { Item, ThreadView } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useEffect } from "react";
import { afterEach, expect, test } from "vitest";
import { holdQuote } from "../../lib/quotes.ts";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, stepRow, stepsView, threadView, threadVm } from "../../test/vm.ts";
import { ThreadScreen } from "./ThreadScreen.tsx";

afterEach(() => {
  holdQuote("t1", null);
});

type Toast = NonNullable<ReturnType<typeof useToast>>;
let lastToast: Toast | undefined;

function Toasts() {
  const t = useToast();
  useEffect(() => {
    if (t) lastToast = t;
  }, [t]);
  return <output data-testid="toast">{t?.text}</output>;
}

function client(tv: Partial<ThreadView> = {}): FakeClient {
  const c = new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: { inbound: "refuse" } }))
    .on("modelsList", () => ({
      case: "models",
      value: {
        models: [
          { id: "opus", name: "Opus" },
          { id: "sonnet", name: "Sonnet" },
        ],
      },
    }));
  const thread = tv.thread === undefined ? threadVm({ harness: "claude-code", rested: true }) : tv.thread;
  c.threads.set("t1", threadView({ ...tv, thread }));
  if (thread) c.chats.set(thread.project, chatView({ threads: [thread] }));
  return c;
}

function show(c: FakeClient, opts: { wide?: boolean; pane?: boolean } = {}) {
  lastToast = undefined;
  return renderScreen(
    <>
      <Toasts />
      <ThreadScreen id="t1" pane={opts.pane ? <aside data-testid="pane" /> : undefined} />
    </>,
    { client: c, wide: opts.wide },
  );
}

async function pick(user: ReturnType<typeof userEvent.setup>, item: string) {
  await user.click(screen.getByTestId("thread-more"));
  await user.click(screen.getByTestId(item));
}

test("Resolve sends the action and offers Undo, which reopens without a second toast", async () => {
  const user = userEvent.setup();
  const c = show(client());
  await pick(user, "resolve");
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Resolved"));
  expect(c.sentOf("threadAct")).toEqual([{ thread: "t1", action: "resolve" }]);
  expect(lastToast?.action).toBe("Undo");
  const before = lastToast?.id;
  lastToast?.onAction?.();
  await waitFor(() => expect(c.sentOf("threadAct")).toHaveLength(2));
  expect(c.sentOf("threadAct")[1]).toEqual({ thread: "t1", action: "reopen" });
  expect(lastToast?.id).toBe(before);
});

test("a done thread offers Reopen instead of Resolve, and no model capsule", async () => {
  const user = userEvent.setup();
  const c = show(client({ thread: threadVm({ state: "done", harness: "claude-code" }) }));
  await user.click(screen.getByTestId("thread-more"));
  expect(screen.queryByTestId("resolve")).toBeNull();
  await user.click(screen.getByTestId("reopen"));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Reopened"));
  expect(c.sentOf("threadAct")).toEqual([{ thread: "t1", action: "reopen" }]);
  expect(screen.queryByTestId("model-capsule")).toBeNull();
});

test("a refused action toasts the broker's words", async () => {
  const user = userEvent.setup();
  show(client().fail("threadAct", "failed_precondition", "The thread is busy"));
  await pick(user, "resolve");
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("The thread is busy"));
  expect(lastToast?.action).toBeUndefined();
});

test.each([
  [{ state: "working", active: true } as const, "pause", "pause"],
  [{ state: "paused" } as const, "resume", "resume"],
])("a thread that is %j offers %s", async (over, item, action) => {
  const user = userEvent.setup();
  const c = show(client({ thread: threadVm(over) }));
  await pick(user, item);
  await waitFor(() => expect(c.sentOf("threadAct")).toEqual([{ thread: "t1", action }]));
});

test("New Thread opens the sheet from this thread; Cancel closes it", async () => {
  const user = userEvent.setup();
  const c = show(client());
  await pick(user, "new-thread");
  expect(screen.getByRole("dialog", { name: "New Thread" })).toBeTruthy();
  await user.type(screen.getByLabelText("What should it do?"), "Follow up");
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog", { name: "New Thread" })).toBeNull();
  expect(c.sentOf("threadSpawn")).toEqual([]);
});

const call = (id: string, over: Partial<Extract<Item, { type: "tool" }>> = {}): Item => ({
  type: "tool",
  id,
  tsMs: 1,
  status: "completed",
  category: "execute",
  title: "Run the tests",
  native: "Bash",
  input: '{"command":"pnpm test"}',
  output: "12 passed",
  exitCode: 0,
  content: [],
  ...over,
});

test("a computer step in a line's calls shows the screen as it was in the strip's place, and Back to Live goes back", async () => {
  const user = userEvent.setup();
  const c = client({
    screen: { run: "r1", live: true, driving: "agent", caption: "Safari" },
    items: [
      call("c1", { category: "computer", native: "mcp__agent__computer_click", title: "Click at 300, 230" }),
    ],
  });
  c.steps.set("t1", stepsView({ rows: [stepRow({ index: 2, call: "c1", why: "focus the field" })] }));
  show(c);
  await user.click(screen.getByTestId("calls-line"));
  await user.click(screen.getByTestId("call-row"));
  const pic = screen.getByTestId("step-picture");
  expect(pic.textContent).toContain("Click (300, 230)");
  expect(pic.textContent).toContain("focus the field");
  expect(screen.queryByTestId("screen-strip")).toBeNull();
  expect(screen.queryByTestId("calls-panel")).toBeNull();
  await user.click(screen.getByTestId("back-to-live"));
  expect(screen.getByTestId("screen-strip")).toBeTruthy();
});

test("the strip names the step once, beside the picture; the big screen carries it on the picture", async () => {
  const user = userEvent.setup();
  history.replaceState(null, "", "/t/t1");
  show(client({ screen: { run: "run-live-1", live: true, driving: "agent", caption: "Safari" } }));
  expect(within(screen.getByTestId("screen-strip")).getAllByText("Safari")).toHaveLength(1);
  await user.click(screen.getByTestId("screen-open"));
  expect(within(screen.getByTestId("screen-big")).getByText("Safari")).toBeTruthy();
});

test("a thread that waits on a sign-in offers to open it in the Inbox", async () => {
  show(client({ thread: threadVm({ state: "needs_you", signIn: "l 1" }) }));
  await userEvent.click(screen.getByTestId("open-sign-in"));
  expect(location.pathname).toBe("/inbox/l%201");
});

test("the model capsule moves the thread to another model of its agent without naming the agent", async () => {
  const user = userEvent.setup();
  const c = show(client({ thread: threadVm({ harness: "claude-code", model: "opus" }) }));
  await user.click(await screen.findByRole("button", { name: "Model: Opus" }));
  await user.click(await screen.findByRole("button", { name: "Sonnet" }));
  await waitFor(() =>
    expect(c.sentOf("threadSetModel")).toEqual([{ thread: "t1", model: "sonnet", harness: "" }]),
  );
});

test("picking a model of another agent names that agent", async () => {
  const user = userEvent.setup();
  const c = show(client({ thread: threadVm({ harness: "claude-code", model: "opus" }) }));
  await user.click(await screen.findByRole("button", { name: "Model: Opus" }));
  const pop = screen.getByRole("dialog", { name: "Model" });
  expect([...within(pop).getByLabelText<HTMLSelectElement>("Agent").options].map((o) => o.value)).toEqual([
    "claude-code",
    "codex",
    "opencode",
    "grok-build",
    "gemini-cli",
  ]);
  await user.selectOptions(within(pop).getByLabelText("Agent"), "codex");
  await waitFor(() => expect(c.sentOf("modelsList").some((m) => m.harness === "codex")).toBe(true));
  await user.click(await within(pop).findByRole("button", { name: "Sonnet" }));
  await waitFor(() =>
    expect(c.sentOf("threadSetModel")).toEqual([{ thread: "t1", model: "sonnet", harness: "codex" }]),
  );
});

test("a refused model change toasts the broker's words", async () => {
  const user = userEvent.setup();
  const c = client({ thread: threadVm({ harness: "claude-code", model: "opus" }) });
  show(c.fail("threadSetModel", "failed_precondition", "Not while a turn runs"));
  await user.click(await screen.findByRole("button", { name: "Model: Opus" }));
  await user.click(await screen.findByRole("button", { name: "Sonnet" }));
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Not while a turn runs"));
});
