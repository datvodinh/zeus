import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { Sheet } from "./Sheet.tsx";

test("is a modal dialog named by its title, holding its children", () => {
  render(
    <Sheet title="New Schedule" onClose={() => {}}>
      <p>body</p>
    </Sheet>,
  );
  const d = screen.getByRole("dialog", { name: "New Schedule" });
  expect(d.getAttribute("aria-modal")).toBe("true");
  expect(d.className).toBe("msheet");
  expect(d.textContent).toBe("New Schedulebody");
});

test("the partial detent draws the short sheet", () => {
  render(
    <Sheet title="t" onClose={() => {}} detent="partial">
      x
    </Sheet>,
  );
  expect(screen.getByRole("dialog").className).toBe("msheet part");
});

test("step dots show only for a stepped sheet", () => {
  const { rerender } = render(
    <Sheet title="t" onClose={() => {}}>
      x
    </Sheet>,
  );
  expect(screen.queryByLabelText(/^Step/)).toBeNull();
  rerender(
    <Sheet title="t" onClose={() => {}} steps={{ count: 3, current: 1 }}>
      x
    </Sheet>,
  );
  expect(screen.getByLabelText("Step 2 of 3")).toBeTruthy();
});

test("Escape anywhere in the window closes it; other keys do not", async () => {
  const onClose = vi.fn();
  render(
    <Sheet title="t" onClose={onClose}>
      <input aria-label="name" />
    </Sheet>,
  );
  await userEvent.type(screen.getByLabelText("name"), "ab{Enter}");
  expect(onClose).not.toHaveBeenCalled();
  await userEvent.keyboard("{Escape}");
  expect(onClose).toHaveBeenCalledTimes(1);
});

test("a click on the dim behind closes it; a click inside does not", async () => {
  const onClose = vi.fn();
  const { container } = render(
    <Sheet title="t" onClose={onClose}>
      <p>body</p>
    </Sheet>,
  );
  await userEvent.click(screen.getByText("body"));
  expect(onClose).not.toHaveBeenCalled();
  await userEvent.click(container.querySelector(".mdim") as HTMLElement);
  expect(onClose).toHaveBeenCalledTimes(1);
});

test("once closed and unmounted, Escape no longer reaches it", () => {
  const onClose = vi.fn();
  const { unmount } = render(
    <Sheet title="t" onClose={onClose}>
      x
    </Sheet>,
  );
  unmount();
  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).not.toHaveBeenCalled();
});

test("Escape calls the handler of the latest render, not a stale one", () => {
  const first = vi.fn();
  const second = vi.fn();
  const { rerender } = render(
    <Sheet title="t" onClose={first}>
      x
    </Sheet>,
  );
  rerender(
    <Sheet title="t" onClose={second}>
      x
    </Sheet>,
  );
  fireEvent.keyDown(window, { key: "Escape" });
  expect(first).not.toHaveBeenCalled();
  expect(second).toHaveBeenCalledTimes(1);
});
