import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { ChecklistPin } from "./ChecklistPin.tsx";

test("lists the steps in order: done ones checked, the current one marked, the rest plain", () => {
  render(
    <ChecklistPin
      steps={[
        { text: "Read the code", state: "done" },
        { text: "Write the fix", state: "now" },
        { text: "Open the pull request", state: "todo" },
        { text: "Later", state: "unknown" },
      ]}
    />,
  );
  const rows = [...screen.getByTestId("checklist").children];
  expect(rows.map((r) => r.textContent)).toEqual([
    "Read the code",
    "Write the fix",
    "Open the pull request",
    "Later",
  ]);
  expect(rows.map((r) => r.className)).toEqual(["ck d", "ck n", "ck", "ck"]);
  expect(rows.map((r) => r.querySelector("svg") !== null)).toEqual([true, false, false, false]);
});

test("once the thread is at rest no step is in hand: one left at now is drawn as not done", () => {
  render(<ChecklistPin rested steps={[{ text: "Write the fix", state: "now" }]} />);
  expect(screen.getByTestId("checklist").children[0]?.className).toBe("ck");
});
