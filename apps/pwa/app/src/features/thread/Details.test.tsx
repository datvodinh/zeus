import type { RunVm, ThreadView, ThreadVm } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { at } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { pullVm, threadView, threadVm } from "../../test/vm.ts";
import { Details } from "./Details.tsx";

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

const models = [
  { id: "opus", name: "Opus" },
  { id: "sonnet", name: "Sonnet" },
];

const Said = () => <output data-testid="said">{useToast()?.text}</output>;

function show(thread: Partial<ThreadVm> = {}, view: Partial<ThreadView> = {}, wide = false) {
  const client = new FakeClient().on("modelsList", () => ({ case: "models", value: { models } }));
  const tv = threadView({ thread: threadVm({ harness: "claude-code", ...thread }), ...view });
  renderScreen(
    <>
      <Details tv={tv} onClose={() => {}} />
      <Said />
    </>,
    { client, wide },
  );
  return client;
}

const sheet = () => within(screen.getByTestId("details"));

test("the model is the thread's, else its last run's, and only listed ones are offered", async () => {
  const c = show({}, { runs: [run({ model: "sonnet" })] });
  const model = await screen.findByTestId<HTMLSelectElement>("model");
  expect([model.value, [...model.options].map((o) => o.text)]).toEqual(["sonnet", ["Opus", "Sonnet"]]);
  await userEvent.selectOptions(model, "opus");
  await waitFor(() => expect(c.sentOf("threadSetModel")).toEqual([{ thread: "t1", model: "opus" }]));
});

test("a script has no models to choose and no other agent to move to", async () => {
  show({ harness: "script" });
  expect(sheet().getByText("Default")).toBeTruthy();
  expect(screen.queryByTestId("model")).toBeNull();
  await userEvent.click(screen.getByTestId("agent"));
  expect(screen.queryByTestId("model-popover")).toBeNull();
});

test("how messages from threads come in is sent, and a refusal is said", async () => {
  const c = show();
  await userEvent.selectOptions(screen.getByTestId("inbound"), "refuse");
  await waitFor(() => expect(c.sentOf("threadSetInbound")).toEqual([{ thread: "t1", inbound: "refuse" }]));
  c.fail("threadSetInbound", "internal", "Could not save");
  await userEvent.selectOptions(screen.getByTestId("inbound"), "ask");
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Could not save"));
});

test("a thread that moved says from where to where, with each run's times and its branch", async () => {
  show(
    { createdMs: at(2026, 3, 10, 9) },
    {
      runs: [
        run({
          id: "r1",
          machineName: "Studio",
          startedMs: at(2026, 3, 10, 9),
          endedMs: at(2026, 3, 10, 10, 30),
        }),
        run({ id: "r2", machine: "m 2", machineName: "Mini", startedMs: at(2026, 3, 10, 11) }),
      ],
      pulls: [pullVm({ head: "" }), pullVm({ head: "fix-login" })],
    },
  );
  expect(screen.getByTestId("moved").textContent).toBe("Moved from Studio to Mini");
  expect(sheet().getByText("9:00 – 10:30")).toBeTruthy();
  expect(sheet().getByText("11:00 – now")).toBeTruthy();
  expect(sheet().getByText("fix-login")).toBeTruthy();
  await userEvent.click(sheet().getByText("Machine"));
  expect(location.pathname).toBe("/machines/m%202");
});
