import type { RunVm, ThreadView, ThreadVm } from "@app/client";
import { act, cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, test, vi } from "vitest";
import { holdQuote } from "../../lib/quotes.ts";
import { takeSeed } from "../../lib/threadSeed.ts";
import { hideToast, takeToastAction, useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { item } from "../../test/feedItems.ts";
import { renderScreen, type Shell } from "../../test/render.tsx";
import {
  chatView,
  desktopVm,
  fleetView,
  inboxView,
  loginVm,
  machineVm,
  questionVm,
  threadView,
  threadVm,
} from "../../test/vm.ts";
import { ThreadScreen } from "./ThreadScreen.tsx";

afterEach(() => {
  holdQuote("t1", null);
  hideToast();
  history.replaceState(null, "", "/");
});

const run = (over: Partial<RunVm> = {}): RunVm => ({
  id: "r1",
  machine: "m1",
  machineName: "Studio",
  state: "running",
  harness: "claude-code",
  model: "",
  startedMs: 0,
  endedMs: 0,
  ...over,
});

const models = [
  { id: "opus", name: "Opus" },
  { id: "sonnet", name: "Sonnet" },
];

function client(thread: Partial<ThreadVm> = {}, view: Partial<ThreadView> = {}): FakeClient {
  const t = threadVm({ harness: "claude-code", active: true, ...thread });
  const c = new FakeClient()
    .on("modelsList", () => ({ case: "models", value: { models } }))
    .on("machineList", () => ({ case: "machines", value: { machines: [] } }));
  c.threads.set("t1", threadView({ thread: t, runs: [run()], ...view }));
  c.chats.set("p1", chatView({ threads: [t] }));
  return c;
}

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

const show = (c: FakeClient, shell: Shell = {}) =>
  renderScreen(
    <>
      <ThreadScreen id="t1" />
      <Said />
    </>,
    { client: c, ...shell },
  );

const said = () => screen.getByTestId("said").textContent;
const acts = (c: FakeClient) => c.sentOf("threadAct").map((x) => x.action);

async function pick(id: string) {
  await userEvent.click(screen.getByTestId("thread-more"));
  await userEvent.click(screen.getByTestId(id));
}

const offered = async () => {
  await userEvent.click(screen.getByTestId("thread-more"));
  return screen.getAllByRole("menuitem").map((m) => m.textContent);
};

describe("the menu", () => {
  test.each([
    ["at work", {}, ["Pause", "New Thread", "Mark as Done"]],
    ["waiting for its turn", { active: false }, ["New Thread", "Mark as Done"]],
    ["paused", { state: "paused" as const }, ["Resume", "New Thread", "Mark as Done"]],
    ["done", { state: "done" as const }, ["New Thread", "Reopen"]],
  ])("of a thread %s", async (_, over, want) => {
    show(client(over));
    expect(await offered()).toEqual(want);
  });

  test("Mark as Done can be taken back once, and taking it back says nothing more", async () => {
    const c = show(client());
    await pick("resolve");
    await waitFor(() => expect(said()).toBe("Marked as done"));
    act(() => void takeToastAction());
    await waitFor(() => expect(acts(c)).toEqual(["resolve", "reopen"]));
    expect(said()).not.toBe("Reopened");
  });

  test("an action the broker refuses is said in its words", async () => {
    show(client().fail("threadAct", "failed_precondition", "The thread is busy"));
    await pick("resolve");
    await waitFor(() => expect(said()).toBe("The thread is busy"));
  });

  test("New Thread opens the page every plus opens, from this thread", async () => {
    show(client());
    await pick("new-thread");
    expect(location.pathname).toBe("/p/p1/threads/new");
    expect(takeSeed()).toMatchObject({ from: "t1" });
  });

  test("one with its own choice of who can message it shows it and gives it up", async () => {
    const c = show(client({ inbound: "refuse" }));
    expect(await offered()).toEqual(["Pause", "New Thread", "Threads can messageNo one", "Mark as Done"]);
    await userEvent.click(screen.getByTestId("inbound"));
    const own = within(await screen.findByTestId("inbound-menu"));
    expect(own.getAllByRole("menuitemradio").map((m) => m.textContent)).toEqual([
      "As in Settings",
      "Each other",
      "Ask me first",
      "No one",
    ]);
    await userEvent.click(own.getByText("As in Settings"));
    expect(c.sentOf("threadSetInbound")).toEqual([{ thread: "t1", inbound: "" }]);
  });
});

const studio = (online: boolean) => {
  const c = client();
  c.fleet = fleetView({ machines: [machineVm({ id: "m1", name: "Studio", online })] });
  return c;
};

describe("the machine it runs on", () => {
  test("a phone shows its screen with a dot, and one press names it and opens its page", async () => {
    show(studio(true));
    const icon = screen.getByRole("button", { name: "Studio, Connected" });
    expect(icon.textContent).toBe("");
    await userEvent.click(icon);
    expect(screen.getByTestId("open-thread-machine").textContent).toBe("StudioConnected");
    await userEvent.click(screen.getByTestId("open-thread-machine"));
    expect(location.pathname).toBe("/machines/m1");
  });

  test("a panel names it where both names fit and from its first width on, a narrower one shows the screen", async () => {
    let room = 20;
    let pane = 380;
    vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockImplementation(() => pane);
    vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockImplementation(function (this: HTMLElement) {
      if (this.classList.contains("grow")) return room;
      return this.classList.contains("sizer") ? 90 : 28;
    });
    show(studio(true), { wide: true });
    expect(screen.getByRole("button", { name: "Studio, Connected" }).textContent).toBe("");
    cleanup();
    pane = 414;
    show(studio(true), { wide: true });
    expect(screen.getByRole("button", { name: "Studio, Connected" }).style.maxWidth).toBe("38px");
    cleanup();
    room = 80;
    show(studio(false), { wide: true });
    const named = screen.getByRole("button", { name: "Studio, Offline" });
    expect(named.textContent).toBe("Studio");
    await userEvent.click(named);
    expect(location.pathname).toBe("/machines/m1");
  });

  test("a thread that never ran has none", () => {
    show(client({}, { runs: [] }));
    expect(screen.queryByTestId("thread-machine")).toBeNull();
  });
});

describe("the title", () => {
  const plan = [
    { text: "Read the form", state: "done", doneMs: 1 },
    { text: "Write the fix", state: "now", doneMs: 0 },
    { text: "Run the tests", state: "todo", doneMs: 0 },
  ];

  test.each([false, true])(
    "stands over the step in hand, says how far it is and opens the plan; Escape closes it (wide %s)",
    async (wide) => {
      show(client({}, { plan }), { wide });
      expect(screen.getByTestId("thread-status").textContent).toBe("Write the fix");
      expect(screen.getByTestId("plan-count").textContent).toBe("2/3");
      await userEvent.click(screen.getByTestId("thread-capsule"));
      expect(screen.getAllByTestId("plan-step").map((s) => [s.textContent, s.dataset.state])).toEqual([
        ["Read the form", "done"],
        ["Write the fix", "now"],
        ["Run the tests", "todo"],
      ]);
      await userEvent.keyboard("{Escape}");
      expect(screen.queryByTestId("plan-panel")).toBeNull();
    },
  );

  test("without a plan it stands over what the agent does, and opens nothing", async () => {
    show(client({ latest: "Reading app.ts" }), { wide: true });
    expect(screen.getByTestId("thread-status").textContent).toBe("Reading app.ts");
    expect(screen.queryByTestId("plan-count")).toBeNull();
    await userEvent.click(screen.getByTestId("thread-capsule"));
    expect(screen.queryByTestId("plan-panel")).toBeNull();
  });

  test("a finished thread has its whole plan done", async () => {
    show(client({ state: "done", active: false }, { plan }));
    expect(screen.getByTestId("thread-status").textContent).toBe("Done");
    await userEvent.click(screen.getByTestId("thread-capsule"));
    expect(screen.getAllByTestId("plan-step").map((s) => s.dataset.state)).toEqual(["done", "done", "done"]);
  });
});

describe("the box", () => {
  const broke = {
    state: "failed" as const,
    active: false,
    reason: "The disk is full",
    fix: "Free some space",
  };

  test.each([false, true])(
    "a failed thread says in the chat why and what helps, runs again, and the box stays free (wide %s)",
    async (wide) => {
      const end = item("finished", { summary: broke.reason, failed: true, outputs: [] });
      const c = show(client(broke, { items: [end] }), { wide });
      const card = within(screen.getByTestId("thread-feed")).getByTestId("thread-failed");
      expect(screen.getAllByText("The disk is full")).toEqual([within(card).getByText("The disk is full")]);
      expect(card.textContent).toContain("Free some space");
      await userEvent.click(screen.getByTestId("retry"));
      expect(acts(c)).toEqual(["retry"]);
      await userEvent.type(screen.getByRole("textbox", { name: "Message" }), "Try the other host{Enter}");
      await waitFor(() =>
        expect(c.sentOf("threadSend")).toMatchObject([{ thread: "t1", text: "Try the other host" }]),
      );
    },
  );

  test("the lines you asked about go with your message and leave the box; refused, both stay", async () => {
    const quote = { path: "src/main.ts", startLine: 3, endLine: 9, side: "new" as const, text: "let a" };
    const c = client().fail("threadSend", "gone", "The thread is gone");
    act(() => holdQuote("t1", quote));
    show(c);
    const field = screen.getByRole<HTMLTextAreaElement>("textbox");
    await userEvent.type(field, "Why?{Enter}");
    await waitFor(() => expect(said()).toBe("The thread is gone"));
    expect([field.value, screen.queryAllByTestId("quote-chip").length]).toEqual(["Why?", 1]);
    c.on("threadSend", () => undefined);
    await userEvent.type(field, "{Enter}");
    await waitFor(() => expect(screen.queryByTestId("quote-chip")).toBeNull());
    expect(c.sentOf("threadSend").at(-1)).toMatchObject({ text: "Why?", quote });
  });

  const signIn = "login:codex:m1";
  const waits = (login?: string) => {
    const c = client({ state: "needs_you", signIn });
    c.inbox = inboxView({ logins: login ? [loginVm({ id: login })] : [] });
    return c;
  };

  test("a thread that waits for a sign-in opens it in the Inbox", async () => {
    const c = show(waits(signIn));
    await userEvent.click(screen.getByTestId("open-sign-in"));
    expect(location.pathname).toBe("/inbox/login%3Acodex%3Am1");
    expect(c.sentOf("signInStart")).toEqual([]);
  });

  test("a sign-in you closed is asked for again, and what stops it is said", async () => {
    const c = show(waits().fail("signInStart", "unavailable", "Studio is offline"));
    await userEvent.click(screen.getByTestId("open-sign-in"));
    await waitFor(() => expect(said()).toBe("Studio is offline"));
    expect(location.pathname).toBe("/");
    c.on("signInStart", () => undefined);
    await userEvent.click(screen.getByTestId("open-sign-in"));
    await waitFor(() => expect(location.pathname).toBe("/inbox/login%3Acodex%3Am1"));
    expect(c.sentOf("signInStart").at(-1)).toEqual({ machine: "m1", harness: "codex" });
  });

  test.each([true, false])(
    "it moves the thread to another model, and to another agent by name (wide %s)",
    async (wide) => {
      const c = show(client({ model: "opus" }), { wide });
      await userEvent.click(await screen.findByRole("button", { name: "Model: Opus" }));
      await userEvent.click(await screen.findByRole("radio", { name: /Sonnet/ }));
      await userEvent.click(screen.getByTestId("model-capsule"));
      await userEvent.selectOptions(screen.getByTestId("model-agent"), "codex");
      await userEvent.click(await screen.findByRole("radio", { name: /Sonnet/ }));
      await waitFor(() =>
        expect(c.sentOf("threadSetModel")).toEqual([
          { thread: "t1", model: "sonnet", harness: "" },
          { thread: "t1", model: "sonnet", harness: "codex" },
        ]),
      );
    },
  );

  test.each([
    ["a done thread", { state: "done" }],
    ["a thread whose agent is a script", { harness: "script" }],
  ] as const)("%s offers no model", (_, over) => {
    show(client(over), { wide: true });
    expect(screen.queryByTestId("model-capsule")).toBeNull();
  });
});

describe("its screen", () => {
  const live = { run: "run-1", live: true, driving: "agent", caption: "Safari" } as ThreadView["screen"];

  test("a press on the picture opens it over the phone, and Close takes it away", async () => {
    show(client({}, { screen: live }));
    await userEvent.click(screen.getByRole("button", { name: "Open the screen of Studio" }));
    const page = within(screen.getByTestId("screen-big"));
    expect(page.getByText("Studio")).toBeTruthy();
    expect(page.queryByTestId("desktop-control")).toBeNull();
    await userEvent.click(page.getByRole("button", { name: "Close" }));
    expect(screen.queryByTestId("screen-big")).toBeNull();
  });

  test("only the machine's own screen can be taken over", async () => {
    const c = client({}, { screen: live });
    c.fleet = fleetView({ desktops: [desktopVm({ kind: "host", run: "run-1" })] });
    show(c);
    await userEvent.click(screen.getByTestId("screen-open"));
    await userEvent.click(screen.getByTestId("desktop-control"));
    expect(location.pathname).toBe("/machines/m1/desktops/run%3Arun-1/control");
  });

  test("on the desk the picture goes to the screen's own page", async () => {
    const c = client({}, { screen: live });
    c.fleet = fleetView({ desktops: [desktopVm({ id: "d1", machine: "m1", run: "run-1" })] });
    show(c, { wide: true });
    await userEvent.click(screen.getByTestId("screen-open"));
    expect(location.pathname).toBe("/machines/m1/desktops/d1");
  });
});

test.each([false, true])(
  "a question it asks stands in the chat, the box stays free and the last line is gone (wide %s)",
  (wide) => {
    const ask = item("question", { question: questionVm({ thread: "t1" }) });
    show(client({}, { items: [ask] }), { wide });
    expect(within(screen.getByTestId("thread-feed")).getByTestId("item-title").textContent).toBe(
      "Which database?",
    );
    expect(screen.getByRole("textbox", { name: "Message" })).toBeTruthy();
    expect(screen.queryByTestId("tail")).toBeNull();
  },
);

test("a thread that is not there says so", () => {
  const c = new FakeClient();
  c.threads.set("t1", threadView({ thread: null, loaded: true }));
  show(c);
  expect(screen.getByTestId("gone")).toBeTruthy();
});
