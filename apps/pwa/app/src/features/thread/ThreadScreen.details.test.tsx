import type { RunVm, ThreadView } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { clock } from "../../lib/format.ts";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, threadView, threadVm } from "../../test/vm.ts";
import { ThreadScreen } from "./ThreadScreen.tsx";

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
    .on("settingsGet", () => ({ case: "settings", value: { inbound: "ask" } }))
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

test("messages from threads inherit the workspace's setting", async () => {
  const c = client({ thread: threadVm({ harness: "claude-code" }) });
  show(c);
  await waitFor(() => expect(c.sentOf("settingsGet")).toHaveLength(1));
  await waitFor(() =>
    expect(screen.getByTestId<HTMLSelectElement>("inbound").options[0]?.textContent).toBe("Ask · Default"),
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
