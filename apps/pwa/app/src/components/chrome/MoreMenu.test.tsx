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

test("closed until the button is pressed, which then says it is pressed", () => {
  show();
  expect(screen.queryByRole("menu")).toBeNull();
  open();
  expect(screen.getAllByRole("menuitem").map((i) => i.textContent)).toEqual(["Rename", "Archive"]);
  expect(screen.getByTestId("more").getAttribute("aria-pressed")).toBe("true");
});

test("an item runs its action and closes the menu", () => {
  const { a, b } = show();
  open();
  fireEvent.click(screen.getByTestId("rename"));
  expect(a).toHaveBeenCalledTimes(1);
  expect(b).not.toHaveBeenCalled();
  expect(screen.queryByRole("menu")).toBeNull();
});

test("a click anywhere else closes it without running anything", () => {
  const { a, b } = show();
  open();
  fireEvent.click(document.body);
  expect(screen.queryByRole("menu")).toBeNull();
  expect(a).not.toHaveBeenCalled();
  expect(b).not.toHaveBeenCalled();
});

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
