import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { NewThreadSheet } from "./NewThreadSheet.tsx";

afterEach(() => {
  history.replaceState(null, "", "/");
});

function open(client = new FakeClient()) {
  client.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio", role: "computer" }),
      machineVm({ id: "m2", name: "Builder", role: "code" }),
      machineVm({ id: "m3", name: "Laptop", role: "computer", status: "pending" }),
      machineVm({ id: "m4", name: "Render", role: "computer" }),
    ],
  });
  const onClose = vi.fn();
  renderScreen(<NewThreadSheet from="t1" onClose={onClose} />, { client });
  return { client, onClose, user: userEvent.setup() };
}

const start = () => screen.getByTestId<HTMLButtonElement>("sheet-primary");

test("the title follows the goal until it is edited", async () => {
  const { user } = open();
  const goal = screen.getByLabelText("What should it do?");
  const title = screen.getByLabelText<HTMLInputElement>("Title");
  await user.type(goal, "Email the totals. Then rest");
  expect(title.value).toBe("Email the totals");
  await user.clear(title);
  await user.type(title, "Totals");
  await user.type(goal, " more");
  expect(title.value).toBe("Totals");
});

test("Start sends thread.spawn from the thread and opens the new one", async () => {
  const c = new FakeClient().on("threadSpawn", () => ({
    case: "threadDetail",
    value: { thread: { id: "t9", title: "Email the totals" } },
  }));
  const { client, onClose, user } = open(c);
  await user.type(screen.getByLabelText("What should it do?"), "  Email the totals. Use the list. ");
  await user.selectOptions(screen.getByLabelText("Runs on"), "Render");
  await user.click(start());
  await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  expect(client.sentOf("threadSpawn")).toEqual([
    {
      fromThread: "t1",
      goal: "Email the totals. Use the list.",
      title: "Email the totals",
      needs: { prefer: ["Render"] },
    },
  ]);
  expect(location.pathname).toBe("/t/t9");
});

test("a refused spawn shows the broker's words and keeps the sheet", async () => {
  const c = new FakeClient().fail("threadSpawn", "bad_request", "That thread has 8 open threads.");
  const { onClose, user } = open(c);
  await user.type(screen.getByLabelText("What should it do?"), "Go");
  await user.click(start());
  expect(await screen.findByText("That thread has 8 open threads.")).toBeTruthy();
  expect(onClose).not.toHaveBeenCalled();
  expect(screen.getByRole("dialog", { name: "New Thread" })).toBeTruthy();
  expect(location.pathname).toBe("/");
});
