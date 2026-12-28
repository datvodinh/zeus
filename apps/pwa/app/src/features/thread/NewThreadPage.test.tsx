import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { seedThread } from "../../lib/threadSeed.ts";
import { hideToast, useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { NewThreadPage } from "./NewThreadPage.tsx";

afterEach(() => {
  hideToast();
  history.replaceState(null, "", "/");
});

const models = [
  { id: "opus", name: "Opus", isDefault: true },
  { id: "sonnet", name: "Sonnet" },
];

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

function show(wide = false) {
  const client = new FakeClient()
    .on("modelsList", () => ({ case: "models", value: { models } }))
    .on("threadSpawn", () => ({ case: "threadDetail", value: { thread: { id: "t9" } } }));
  client.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio", role: "computer" }),
      machineVm({ id: "m2", name: "Builder", role: "code" }),
      machineVm({ id: "m3", name: "Laptop", role: "computer", status: "pending" }),
    ],
  });
  history.replaceState(null, "", "/p/p1/threads/new");
  renderScreen(
    <>
      <NewThreadPage project="p1" />
      <Said />
    </>,
    { client, wide, place: wide ? "pane" : "main" },
  );
  return client;
}

const box = () => screen.getByRole<HTMLTextAreaElement>("textbox", { name: "What should it do?" });

test("the pills say where it runs and on which model; the first message starts it there", async () => {
  const client = show();
  await userEvent.click(screen.getByTestId("machine-pill"));
  expect(screen.getAllByRole("menuitemradio").map((m) => m.textContent)).toEqual(["Any machine", "Studio"]);
  await userEvent.click(screen.getByRole("menuitemradio", { name: "Studio" }));
  await userEvent.click(screen.getByTestId("model-capsule"));
  await userEvent.selectOptions(screen.getByTestId("model-agent"), "codex");
  await userEvent.click(await screen.findByRole("radio", { name: /Sonnet/ }));
  await userEvent.type(box(), "Go{Enter}");
  await waitFor(() => expect(location.pathname).toBe("/t/t9"));
  expect(client.sentOf("threadSpawn")).toEqual([
    { project: "p1", goal: "Go", harness: "codex", model: "sonnet", needs: { prefer: ["Studio"] } },
  ]);
});

test("left as it is, it runs anywhere on the project's own model", async () => {
  const client = show();
  await userEvent.type(box(), "Go{Enter}");
  await waitFor(() =>
    expect(client.sentOf("threadSpawn")).toEqual([{ project: "p1", goal: "Go", harness: "", model: "" }]),
  );
});

test("a refused start says why and keeps what was written", async () => {
  show().fail("threadSpawn", "bad_request", "No machine can take it.");
  await userEvent.type(box(), "Go{Enter}");
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("No machine can take it."));
  expect([location.pathname, box().value]).toEqual(["/p/p1/threads/new", "Go"]);
});

test("words handed over from elsewhere are in the box, once", () => {
  act(() => seedThread({ words: "Look at the checks" }));
  show();
  expect(box().value).toBe("Look at the checks");
});

test("opened from a thread, it begins with what that thread did", async () => {
  act(() => seedThread({ from: "t1" }));
  const client = show();
  await userEvent.type(box(), "Go{Enter}");
  await waitFor(() => expect(client.sentOf("threadSpawn")).toMatchObject([{ goal: "Go", fromThread: "t1" }]));
});
