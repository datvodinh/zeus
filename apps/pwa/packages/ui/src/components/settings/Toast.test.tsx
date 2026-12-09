import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Toast } from "./Toast.tsx";

test("is a status that says its text, with no button when there is no action", () => {
  render(<Toast text="Copied" />);
  expect(screen.getByRole("status").textContent).toBe("Copied");
  expect(screen.queryByRole("button")).toBeNull();
});

test("an action is a button that calls onAction", async () => {
  const onAction = vi.fn();
  render(<Toast text="Thread stopped" action="Undo" onAction={onAction} />);
  await userEvent.click(screen.getByRole("button", { name: "Undo" }));
  expect(onAction).toHaveBeenCalledTimes(1);
});
