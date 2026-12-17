import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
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
