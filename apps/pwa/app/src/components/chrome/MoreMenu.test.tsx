import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { MoreMenu } from "./MoreMenu.tsx";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

function show() {
  const a = vi.fn();
  const b = vi.fn();
  render(
    <MoreMenu
      testId="more"
      items={[
        { label: "Rename", onClick: a, testId: "rename" },
        { label: "Archive", onClick: b },
      ]}
    />,
  );
  return { a, b };
}
const open = () => {
  fireEvent.click(screen.getByTestId("more"));
  act(() => void vi.advanceTimersByTime(0));
};

test("the button closes it again", () => {
  show();
  open();
  fireEvent.click(screen.getByTestId("more"));
  expect(screen.queryByRole("menu")).toBeNull();
});

test("the item under the pointer is lit, and only that one", () => {
  show();
  open();
  const [first, second] = screen.getAllByRole("menuitem");
  fireEvent.mouseEnter(second as HTMLElement);
  expect(second?.className).toBe("on");
  expect(first?.className).toBe("");
  fireEvent.mouseLeave(second as HTMLElement);
  expect(second?.className).toBe("");
});
