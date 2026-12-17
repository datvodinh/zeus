import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ControlMore } from "./ControlBar.tsx";

test("More opens Paste and Right Click, and each closes it", async () => {
  const onPaste = vi.fn();
  const onRightClick = vi.fn();
  const user = userEvent.setup();
  render(<ControlMore onPaste={onPaste} onRightClick={onRightClick} />);
  expect(screen.queryByRole("menu")).toBeNull();
  await user.click(screen.getByTestId("control-more"));
  expect(screen.getAllByRole("menuitem").map((m) => m.textContent)).toEqual(["Paste", "Right Click"]);
  await user.click(screen.getByTestId("control-right-click"));
  expect(onRightClick).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("menu")).toBeNull();
  await user.click(screen.getByTestId("control-more"));
  await user.click(screen.getByTestId("control-paste"));
  expect(onPaste).toHaveBeenCalledTimes(1);
});
