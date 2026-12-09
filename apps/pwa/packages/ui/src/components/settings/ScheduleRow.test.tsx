import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ScheduleRow } from "./ScheduleRow.tsx";

const base = { name: "Nightly", nextRun: "Tomorrow 9:00", lastResult: "Done", on: true };
const row = () => screen.getByTestId("schedule-row");

test.each([
  ["Tomorrow 9:00", "Done", "Tomorrow 9:00 · Done"],
  ["Tomorrow 9:00", "", "Tomorrow 9:00"],
  ["", "Failed", "Failed"],
  ["", "", ""],
])("next run %j and last result %j read %j", (nextRun, lastResult, want) => {
  render(
    <ScheduleRow
      {...base}
      nextRun={nextRun}
      lastResult={lastResult}
      onToggle={() => {}}
      onClick={() => {}}
    />,
  );
  expect(row().querySelector("small")?.textContent).toBe(want);
  expect(row().querySelector("b")?.textContent).toBe("Nightly");
});

test("click and Enter open the schedule; selected marks the row", async () => {
  const onClick = vi.fn();
  render(<ScheduleRow {...base} selected onToggle={() => {}} onClick={onClick} />);
  expect(row().className).toBe("mrow on");
  await userEvent.click(row().querySelector("b") as HTMLElement);
  fireEvent.keyDown(row(), { key: "Enter" });
  fireEvent.keyDown(row(), { key: " " });
  expect(onClick).toHaveBeenCalledTimes(2);
});

test("the switch is named after the schedule and turns it off without opening the row", async () => {
  const onClick = vi.fn();
  const onToggle = vi.fn();
  render(<ScheduleRow {...base} onToggle={onToggle} onClick={onClick} />);
  const sw = screen.getByRole("switch", { name: "Nightly on" });
  expect(sw.getAttribute("aria-checked")).toBe("true");
  await userEvent.click(sw);
  expect(onToggle).toHaveBeenCalledWith(false);
  expect(onClick).not.toHaveBeenCalled();
});

test("Enter on the focused switch flips it and does not open the row", async () => {
  const onClick = vi.fn();
  const onToggle = vi.fn();
  const user = userEvent.setup();
  render(<ScheduleRow {...base} on={false} onToggle={onToggle} onClick={onClick} />);
  screen.getByRole("switch").focus();
  await user.keyboard("{Enter}");
  expect(onToggle).toHaveBeenCalledWith(true);
  expect(onClick).not.toHaveBeenCalled();
});
