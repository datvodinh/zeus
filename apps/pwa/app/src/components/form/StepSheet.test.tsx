import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { StepSheet } from "./StepSheet.tsx";

function show(props: Partial<Parameters<typeof StepSheet>[0]> = {}) {
  const onClose = vi.fn();
  render(
    <StepSheet
      title="Sign In"
      onClose={onClose}
      foot={<button type="button">Go</button>}
      testId="sheet"
      {...props}
    >
      body
    </StepSheet>,
  );
  return onClose;
}

test("a modal dialog named by its title, with body and foot", () => {
  show();
  const d = screen.getByRole("dialog", { name: "Sign In" });
  expect(d.getAttribute("aria-modal")).toBe("true");
  expect(d.querySelector(".sbody")?.textContent).toBe("body");
  expect(screen.getByRole("button", { name: "Go" })).toBeTruthy();
});

test("Close, Escape and a click outside all close it; other keys do not", async () => {
  const onClose = show();
  fireEvent.keyDown(window, { key: "Enter" });
  expect(onClose).not.toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  fireEvent.keyDown(window, { key: "Escape" });
  await userEvent.click(document.querySelector(".mdim") as Element);
  expect(onClose).toHaveBeenCalledTimes(3);
});

test("with a step behind it, the button is Back and goes back instead of closing", async () => {
  const onBack = vi.fn();
  const onClose = show({ onBack });
  expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
  await userEvent.click(screen.getByTestId("sheet-back"));
  expect(onBack).toHaveBeenCalledTimes(1);
  expect(onClose).not.toHaveBeenCalled();
});

test("a sheet with one way out hides its close button and ignores Escape", () => {
  const onClose = show({ noClose: true });
  expect(screen.getByTestId("sheet-close").style.visibility).toBe("hidden");
  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).not.toHaveBeenCalled();
});

test("after unmount Escape reaches nobody", () => {
  const onClose = vi.fn();
  const { unmount } = render(
    <StepSheet title="t" onClose={onClose} foot={null}>
      x
    </StepSheet>,
  );
  unmount();
  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).not.toHaveBeenCalled();
});
