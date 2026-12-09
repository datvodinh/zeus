import type { RunVm, ThreadView } from "@app/client";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { clock } from "../../lib/format.ts";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, threadView, threadVm } from "../../test/vm.ts";
import { TakeoverScreen, ThreadScreen } from "./ThreadScreen.tsx";

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

const run = (over: Partial<RunVm>): RunVm => ({
  id: "r1",
  machine: "m1",
  machineName: "Studio",
  state: "done",
  harness: "claude-code",
  model: "",
  startedMs: 0,
  endedMs: 0,
  ...over,
});

function client(tv: Partial<ThreadView> = {}): FakeClient {
  const c = new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: { envInbound: { staging: "ask" } } }))
    .on("modelsList", () => ({
      case: "models",
      value: {
        models: [
          { id: "opus", name: "Opus" },
          { id: "sonnet", name: "Sonnet" },
        ],
      },
    }));
  const thread = tv.thread ?? threadVm({ harness: "claude-code" });
  c.threads.set("t1", threadView({ ...tv, thread }));
  c.chats.set("p1", chatView({ threads: [thread] }));
  return c;
}

const show = (c: FakeClient, wide = true, pane = false) =>
  renderScreen(
    <>
      <Toasts />
      <ThreadScreen id="t1" pane={pane ? <aside data-testid="pane" /> : undefined} />
    </>,
    { client: c, wide },
  );

const cell = (label: string) => {
  const el = within(screen.getByTestId("details")).getByText(label).closest(".mcell");
  return el?.querySelector(".v")?.textContent;
};

test("wide: the inspector is always shown beside the conversation", () => {
  show(client());
  expect(screen.getByTestId("thread-inspector")).toBeTruthy();
});

test("phone: Details replaces the conversation from the menu, and Conversation brings it back", async () => {
  const user = userEvent.setup();
  show(client(), false);
  expect(screen.queryByTestId("thread-inspector")).toBeNull();
  await user.click(screen.getByTestId("thread-more"));
  await user.click(screen.getByRole("menuitem", { name: "Details" }));
  expect(screen.getByTestId("thread-inspector")).toBeTruthy();
  expect(screen.getByTestId("thread-feed").closest(".mchat")?.className).toContain("hide-mob");
  await user.click(screen.getByTestId("thread-more"));
  await user.click(screen.getByRole("menuitem", { name: "Conversation" }));
  expect(screen.queryByTestId("thread-inspector")).toBeNull();
});

test("a pane beside the thread takes the inspector's place", () => {
  show(client(), true, true);
  expect(screen.getByTestId("pane")).toBeTruthy();
  expect(screen.queryByTestId("thread-inspector")).toBeNull();
});

test("Details name the computer of the last run, the agent and each run's span", () => {
  const start = 1_700_000_000_000;
  show(
    client({
      runs: [
        run({ id: "r1", machineName: "Laptop", startedMs: start, endedMs: start + 60_000 }),
        run({ id: "r2", machineName: "Studio", startedMs: start + 120_000 }),
      ],
    }),
  );
  expect(cell("Running on")).toBe("Studio");
  expect(cell("Agent")).toBe("Claude Code");
  expect(screen.getByTestId("moved").textContent).toBe("Moved from Laptop to Studio");
  expect(cell("Laptop")).toBe(`${clock(start)} – ${clock(start + 60_000)}`);
  const spans = [...screen.getByTestId("details").querySelectorAll(".mcell")].map((c) => c.textContent);
  expect(spans.at(-1)).toBe(`Studio${clock(start + 120_000)} – now`);
});

test("without runs it runs on nothing and nothing moved", () => {
  show(client());
  expect(cell("Running on")).toBe("—");
  expect(screen.queryByTestId("moved")).toBeNull();
});

test("runs on one computer did not move", () => {
  show(client({ runs: [run({ id: "r1" }), run({ id: "r2" })] }));
  expect(screen.queryByTestId("moved")).toBeNull();
});

test("the model is the thread's, else the last run's, and changing it is sent", async () => {
  const c = client({ runs: [run({ model: "sonnet" })] });
  show(c);
  const model = await screen.findByTestId<HTMLSelectElement>("model");
  expect(model.value).toBe("sonnet");
  expect([...model.options].map((o) => o.textContent)).toEqual(["Opus", "Sonnet"]);
  await userEvent.selectOptions(model, "opus");
  await waitFor(() => expect(c.sentOf("threadSetModel")).toEqual([{ thread: "t1", model: "opus" }]));
});

test("an agent whose models are not listed shows the model as words", () => {
  show(client({ thread: threadVm({ harness: "script", model: "" }) }));
  expect(cell("Model")).toBe("Default");
  expect(screen.queryByTestId("model")).toBeNull();
});

test.each([
  [{}, "Accept · Dev"],
  [{ needsEnv: "prod" }, "Ask · Prod"],
  [{ needsEnv: "staging" }, "Ask · Staging"],
])("messages from threads inherit the environment's rule: %j reads %s", async (over, word) => {
  const c = client({ thread: threadVm({ harness: "claude-code", ...over }) });
  show(c);
  await waitFor(() => expect(c.sentOf("settingsGet")).toHaveLength(1));
  await waitFor(() =>
    expect(screen.getByTestId<HTMLSelectElement>("inbound").options[0]?.textContent).toBe(word),
  );
});

test("choosing how messages from threads arrive is sent; a refusal is toasted", async () => {
  const user = userEvent.setup();
  const c = client();
  show(c);
  await user.selectOptions(screen.getByTestId("inbound"), "refuse");
  await waitFor(() => expect(c.sentOf("threadSetInbound")).toEqual([{ thread: "t1", inbound: "refuse" }]));
  c.fail("threadSetInbound", "internal", "Could not save");
  await user.selectOptions(screen.getByTestId("inbound"), "ask");
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Could not save"));
});

function takeover(run: string | null) {
  const c = new FakeClient();
  c.threads.set(
    "t1",
    threadView({
      thread: threadVm({ title: "Drive me" }),
      screen: run ? { run, live: true, driving: "you", caption: "" } : null,
    }),
  );
  renderScreen(
    <>
      <Toasts />
      <TakeoverScreen id="t1" />
    </>,
    { client: c, wide: true },
  );
  return c;
}

test("taking over tells the broker you drive, and Hand Back gives the screen back and returns to the thread", async () => {
  const c = takeover("run-take-1");
  expect(screen.getByTestId("title").textContent).toBe("Drive me");
  await waitFor(() => expect(c.sentOf("screenControl")).toEqual([{ run: "run-take-1", takeOver: true }]));
  expect(c.screens()).toEqual(["run-take-1"]);
  await userEvent.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(c.sentOf("screenControl").at(-1)).toEqual({ run: "run-take-1", takeOver: false });
});

test("a refused takeover toasts why", async () => {
  const c = new FakeClient().fail("screenControl", "failed_precondition", "Someone else drives");
  c.threads.set(
    "t1",
    threadView({
      thread: threadVm(),
      screen: { run: "run-take-2", live: true, driving: "you", caption: "" },
    }),
  );
  renderScreen(
    <>
      <Toasts />
      <TakeoverScreen id="t1" />
    </>,
    { client: c },
  );
  await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("Someone else drives"));
});

test("Hand Back still returns to the thread when the broker refuses", async () => {
  const c = new FakeClient().fail("screenControl", "unavailable", "gone");
  c.threads.set(
    "t1",
    threadView({
      thread: threadVm(),
      screen: { run: "run-take-3", live: true, driving: "you", caption: "" },
    }),
  );
  renderScreen(<TakeoverScreen id="t1" />, { client: c });
  await userEvent.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
});

test("without a screen nothing is taken over and Hand Back only navigates", async () => {
  const c = takeover(null);
  await userEvent.click(screen.getByTestId("hand-back"));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(c.sent).toEqual([]);
});

test("Pause pauses the thread, then hands the screen back", async () => {
  const c = takeover("run-take-4");
  await userEvent.click(screen.getByRole("button", { name: "Pause" }));
  await waitFor(() => expect(location.pathname).toBe("/t/t1"));
  expect(c.sentOf("threadAct")).toEqual([{ thread: "t1", action: "pause" }]);
  expect(c.sentOf("screenControl").at(-1)).toEqual({ run: "run-take-4", takeOver: false });
});

test("keys, clicks and scrolls on the screen are sent as input for the run", async () => {
  const c = takeover("run-take-5");
  const live = screen.getByTestId("live-screen");
  fireEvent.keyDown(live, { key: "a" });
  fireEvent.keyDown(live, { key: "Enter" });
  fireEvent.keyDown(live, { key: "c", ctrlKey: true });
  fireEvent.click(live, { clientX: 10, clientY: 20 });
  fireEvent.wheel(live, { deltaY: 120 });
  fireEvent.wheel(live, { deltaY: -5 });
  await waitFor(() => expect(c.sentOf("screenInput")).toHaveLength(6));
  expect(c.sentOf("screenInput")).toEqual([
    { run: "run-take-5", action: "type", x: 0, y: 0, text: "a", dy: 0 },
    { run: "run-take-5", action: "key", x: 0, y: 0, text: "Enter", dy: 0 },
    { run: "run-take-5", action: "key", x: 0, y: 0, text: "c", dy: 0 },
    { run: "run-take-5", action: "click", x: 0, y: 0, text: "", dy: 0 },
    { run: "run-take-5", action: "scroll", x: 0, y: 0, text: "", dy: 3 },
    { run: "run-take-5", action: "scroll", x: 0, y: 0, text: "", dy: -3 },
  ]);
});
