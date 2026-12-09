import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { ThreadChip } from "./ThreadChip.tsx";

const chip = () => screen.getByTestId("thread-chip");

test("shows the title, the status and its screen thumbnail, and opens on click", async () => {
  const onClick = vi.fn();
  render(<ThreadChip title="Fix login" status="Working" screen={<img alt="screen" />} onClick={onClick} />);
  expect(chip().querySelector("b")?.textContent).toBe("Fix login");
  expect(chip().querySelector("small")?.textContent).toBe("Working");
  expect(chip().querySelector(".th img")).not.toBeNull();
  expect(chip().className).toBe("tc");
  await userEvent.click(chip());
  expect(onClick).toHaveBeenCalledTimes(1);
});

test("the inverted chip has no thumbnail, even when a screen is given", () => {
  render(<ThreadChip title="Fix login" status="Working" screen={<img alt="screen" />} inverted />);
  expect(chip().className).toBe("tc inv");
  expect(chip().querySelector(".th")).toBeNull();
  expect(screen.queryByAltText("screen")).toBeNull();
});
