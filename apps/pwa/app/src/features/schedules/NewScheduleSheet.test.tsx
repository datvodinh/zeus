import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { toast } from "../../lib/toast.ts";
import { schedule } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { NewScheduleSheet } from "./NewScheduleSheet.tsx";

vi.mock("../../lib/toast.ts", () => ({ toast: vi.fn() }));

beforeEach(() => {
  vi.mocked(toast).mockClear();
});

function open(client = new FakeClient()) {
  client.on("scheduleSet", ({ schedule: s }: { schedule: { name: string } }) => ({
    case: "schedule",
    value: schedule({ id: "s9", name: s.name }),
  }));
  const onClose = vi.fn();
  const onSaved = vi.fn();
  renderScreen(<NewScheduleSheet project="p1" onClose={onClose} onSaved={onSaved} />, { client });
  return { client, onClose, onSaved, user: userEvent.setup() };
}

const sentSchedule = (c: FakeClient) => c.sentOf("scheduleSet").at(-1).schedule;

test("an agent schedule sends its words as the goal and no script", async () => {
  const { client, user } = open();
  await user.type(screen.getByLabelText("Name"), "Triage");
  await user.click(screen.getByRole("tab", { name: "Agent" }));
  await user.type(screen.getByLabelText("Goal"), "Sort the issues");
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(client.sentOf("scheduleSet")).toHaveLength(1));
  expect(sentSchedule(client)).toMatchObject({ kind: "agent", run: "", goal: "Sort the issues" });
});

async function fill(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText("Name"), "N");
  await user.type(screen.getByLabelText("Script"), "x");
}

test("weekdays at a chosen time become a Monday-to-Friday cron", async () => {
  const { client, user } = open();
  await fill(user);
  await user.selectOptions(screen.getByLabelText("When"), "weekdays");
  await user.clear(screen.getByLabelText("Time"));
  await user.type(screen.getByLabelText("Time"), "17:45");
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(client.sentOf("scheduleSet")).toHaveLength(1));
  expect(sentSchedule(client)).toMatchObject({ cron: "45 17 * * 1-5", every: "" });
});

test("a weekly schedule asks for the day and puts it in the cron", async () => {
  const { client, user } = open();
  await fill(user);
  expect(screen.queryByLabelText("Day")).toBeNull();
  await user.selectOptions(screen.getByLabelText("When"), "weekly");
  await user.selectOptions(screen.getByLabelText("Day"), "Friday");
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(client.sentOf("scheduleSet")).toHaveLength(1));
  expect(sentSchedule(client)).toMatchObject({ cron: "0 8 * * 5" });
});

test("a repeating schedule sends its interval and no cron, and hides the time", async () => {
  const { client, user } = open();
  await fill(user);
  await user.selectOptions(screen.getByLabelText("When"), "every");
  expect(screen.queryByLabelText("Time")).toBeNull();
  await user.selectOptions(screen.getByLabelText("Every"), "6h");
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(client.sentOf("scheduleSet")).toHaveLength(1));
  expect(sentSchedule(client)).toMatchObject({ cron: "", every: "6h" });
});

test("a typed cron line is sent trimmed", async () => {
  const { client, user } = open();
  await fill(user);
  await user.selectOptions(screen.getByLabelText("When"), "cron");
  await user.clear(screen.getByLabelText("Cron"));
  await user.type(screen.getByLabelText("Cron"), " */5 * * * * ");
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(client.sentOf("scheduleSet")).toHaveLength(1));
  expect(sentSchedule(client)).toMatchObject({ cron: "*/5 * * * *", every: "" });
});

test("environment, machine, timeout and notify are sent as picked; only approved machines are offered", async () => {
  const client = new FakeClient();
  client.fleet = fleetView({
    machines: [
      machineVm({ id: "m1", name: "Studio" }),
      machineVm({ id: "m2", name: "Stranger", status: "pending" }),
    ],
  });
  const { user } = open(client);
  await fill(user);
  const runsOn = screen.getByLabelText<HTMLSelectElement>("Runs on");
  expect([...runsOn.options].map((o) => o.textContent)).toEqual(["Any machine", "Studio"]);
  await user.selectOptions(runsOn, "Studio");
  await user.selectOptions(screen.getByLabelText("Timeout"), "30 min");
  await user.selectOptions(screen.getByLabelText("Notify"), "Never");
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(client.sentOf("scheduleSet")).toHaveLength(1));
  expect(sentSchedule(client)).toMatchObject({ machine: "Studio", timeoutS: 1800, notify: "never" });
});

test("a schedule that needs approval says where it waits", async () => {
  const client = new FakeClient();
  const { user, onSaved } = open(client);
  client.on("scheduleSet", () => ({ case: "schedule", value: schedule({ state: "pending_approval" }) }));
  await fill(user);
  await user.click(screen.getByTestId("sheet-primary"));
  await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
  expect(toast).toHaveBeenCalledWith("Waiting for approval in the Inbox");
});

test("a refused save shows the broker's reason, keeps the sheet and can be retried", async () => {
  const client = new FakeClient();
  const { user, onSaved } = open(client);
  client.fail("scheduleSet", "invalid", "The cron line is not valid");
  await fill(user);
  await user.click(screen.getByTestId("sheet-primary"));
  expect((await screen.findByText("The cron line is not valid")).className).toBe("err");
  expect(onSaved).not.toHaveBeenCalled();
  expect(toast).not.toHaveBeenCalled();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});
