import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { StepDots } from "./StepDots.tsx";

const marks = (c: HTMLElement) => [...c.querySelectorAll("i")].map((i) => i.className);

test.each([
  [3, 0, ["on", "", ""], "Step 1 of 3"],
  [3, 1, ["on", "on", ""], "Step 2 of 3"],
  [3, 2, ["on", "on", "on"], "Step 3 of 3"],
  [1, 0, ["on"], "Step 1 of 1"],
  [0, 0, [], "Step 1 of 0"],
] as const)("%i steps at %i fills every dot up to the current one", (count, current, want, label) => {
  const { container } = render(<StepDots count={count} current={current} />);
  expect(marks(container)).toEqual(want);
  expect(screen.getByLabelText(label)).toBeTruthy();
});

test("a current step before the first fills none", () => {
  expect(marks(render(<StepDots count={2} current={-1} />).container)).toEqual(["", ""]);
});
