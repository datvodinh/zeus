import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { schedule } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { fleetView, machineVm } from "../../test/vm.ts";
import { NewScheduleSheet, nameFrom } from "./NewScheduleSheet.tsx";

const Said = () => <output data-testid="said">{useToast()?.text}</output>;

function open(client = new FakeClient()) {
  client.on("scheduleSet", ({ schedule: s }: { schedule: { name: string } }) => ({
    case: "schedule",
    value: schedule({ id: "s9", name: s.name }),
  }));
  client.fleet = fleetView({
    machines: [machineVm(), machineVm({ id: "m2", name: "Stranger", status: "pending" })],
  });
  const onSaved = vi.fn();
  renderScreen(
    <>
      <NewScheduleSheet project="p1" onClose={() => {}} onSaved={onSaved} />
      <Said />
    </>,
    { client },
  );
  const add = async () => {
    await userEvent.click(screen.getByTestId("sheet-primary"));
    await waitFor(() => expect(client.sentOf("scheduleSet").length).toBeGreaterThan(0));
    return client.sentOf("scheduleSet").at(-1).schedule;
  };
  return { client, onSaved, add };
}

const pick = (label: string, value: string) =>
  userEvent.selectOptions(screen.getByRole("combobox", { name: label }), value);
const says = (words: string) => userEvent.type(screen.getByTestId("schedule-what"), words);

test.each([
  ["Check the links.", "Check the links"],
  ["Read the news\nand tell me", "Read the news"],
  [
    "Go through every page of the site and check that no link is broken",
    "Go through every page of the site and check that",
  ],
  ["x".repeat(60), "x".repeat(48)],
  ["  ", ""],
])("%j is named %j", (words, want) => {
  expect(nameFrom(words)).toBe(want);
});

test("words are all it needs: an agent does them every day, named after them", async () => {
  const { add } = open();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(true);
  await says("Sort the issues.");
  expect(await add()).toMatchObject({
    name: "Sort the issues",
    kind: "agent",
    goal: "Sort the issues.",
    run: "",
    cron: "0 8 * * *",
    notify: "on_failure",
    timeoutS: 600,
  });
  await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("Sort the issues is scheduled"));
});

test("a script, its name, its machine and its limit are under More", async () => {
  const { add } = open();
  await says("mise run backup");
  await userEvent.click(screen.getByTestId("schedule-options"));
  await userEvent.type(screen.getByTestId("schedule-name"), "Backup");
  await pick("Done by", "script");
  const on = screen.getByRole<HTMLSelectElement>("combobox", { name: "Machine" });
  expect([...on.options].map((o) => o.text)).toEqual(["Any machine", "Studio"]);
  await pick("Machine", "Studio");
  await pick("Time limit", "1800");
  await pick("Notify me", "never");
  expect(await add()).toMatchObject({
    name: "Backup",
    kind: "script",
    run: "mise run backup",
    goal: "",
    machine: "Studio",
    timeoutS: 1800,
    notify: "never",
  });
});

test.each([
  ["weekdays", "9.30", "", { cron: "30 9 * * 1-5", every: "" }],
  ["weekly", "5 pm", "5", { cron: "0 17 * * 5", every: "" }],
])("%s at %s is saved as its cron", async (repeat, time, day, want) => {
  const { add } = open();
  await says("x");
  await pick("Repeat", repeat);
  if (day) await pick("Day", day);
  await userEvent.type(screen.getByRole("textbox", { name: "At" }), `${time}{Enter}`);
  expect(await add()).toMatchObject(want);
});

test("a time that reads as none goes back to the one before", async () => {
  open();
  const time = screen.getByRole<HTMLInputElement>("textbox", { name: "At" });
  await userEvent.type(time, "soon{Enter}");
  expect(time.value).toBe("8:00");
});

test("a span repeats without a time, and a cron line goes trimmed as you wrote it", async () => {
  const { add } = open();
  await says("x");
  await pick("Repeat", "every");
  expect(screen.queryByRole("textbox", { name: "At" })).toBeNull();
  await pick("Every", "6h");
  await pick("Repeat", "cron");
  const cron = screen.getByRole("textbox", { name: "Cron" });
  await userEvent.clear(cron);
  await userEvent.type(cron, " */5 * * * * ");
  expect(await add()).toMatchObject({ cron: "*/5 * * * *", every: "" });
});

test("one that needs your answer says where it waits", async () => {
  const { client, onSaved } = open();
  client.on("scheduleSet", () => ({ case: "schedule", value: schedule({ state: "pending_approval" }) }));
  await says("x");
  await userEvent.click(screen.getByTestId("sheet-primary"));
  await waitFor(() => expect(onSaved).toHaveBeenCalled());
  expect(screen.getByTestId("said").textContent).toBe("It needs you, in the Inbox");
});

test("a refused one stays open with the reason, and can be sent again", async () => {
  const { client, onSaved } = open();
  client.fail("scheduleSet", "invalid", "The cron line is not valid");
  await says("x");
  await userEvent.click(screen.getByTestId("sheet-primary"));
  expect((await screen.findByRole("alert")).textContent).toBe("The cron line is not valid");
  expect(onSaved).not.toHaveBeenCalled();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});
