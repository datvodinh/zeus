import type { RunVm, ThreadView } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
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
