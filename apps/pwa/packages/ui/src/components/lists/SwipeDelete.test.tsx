import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeAll, expect, test, vi } from "vitest";
import { holdMs } from "../../lib/holdMs.ts";
import { SwipeDelete } from "./SwipeDelete.tsx";

beforeAll(() => {
  HTMLElement.prototype.setPointerCapture = () => {};
});

function show(over: { width?: number } = {}) {
  const onDelete = vi.fn();
  const onOpen = vi.fn();
  render(
    <SwipeDelete onDelete={onDelete}>
      <button type="button" onClick={onOpen}>
        Row
      </button>
    </SwipeDelete>,
  );
  const box = document.querySelector<HTMLElement>(".swd");
  if (box) Object.defineProperty(box, "offsetWidth", { value: over.width ?? 400 });
  return { onDelete, onOpen, box };
}

const finger = (dx: number, dy = 0) => ({
  pointerType: "touch",
  clientX: 300 + dx,
  clientY: 100 + dy,
  pointerId: 1,
});

function drag(el: HTMLElement, dx: number, ms = 400, dy = 0) {
  const now = vi.spyOn(performance, "now").mockReturnValue(0);
  fireEvent.pointerDown(el, finger(0));
  fireEvent.pointerMove(el, finger(dx / 2, dy / 2));
  fireEvent.pointerMove(el, finger(dx, dy));
  now.mockReturnValue(ms);
  fireEvent.pointerUp(el, finger(dx, dy));
  now.mockRestore();
}

test("a long swipe left deletes and the row's own tap does not fire", () => {
  const { onDelete, onOpen, box } = show();
  drag(box as HTMLElement, -200);
  fireEvent.click(screen.getByText("Row"));
  expect(onDelete).toHaveBeenCalledOnce();
  expect(onOpen).not.toHaveBeenCalled();
});

test("an open row closes on a tap and does not open what was tapped", async () => {
  const { onDelete, onOpen, box } = show();
  drag(box as HTMLElement, -100);
  await new Promise((r) => setTimeout(r, 0));
  fireEvent.click(screen.getByText("Row"));
  fireEvent.click(screen.getByText("Row"));
  expect(box?.dataset.state).toBe("rest");
  expect(onOpen).toHaveBeenCalledOnce();
  expect(onDelete).not.toHaveBeenCalled();
});

test.each([
  ["a short swipe", -40, 0],
  ["a scroll", -20, 80],
  ["a swipe right", 120, 0],
])("%s snaps back and deletes nothing", (_, dx, dy) => {
  const { onDelete, box } = show();
  drag(box as HTMLElement, dx, 600, dy);
  expect(onDelete).not.toHaveBeenCalled();
  expect(box?.dataset.state).toBe("rest");
});

test("a finger that rested holds the row, and the row stays where it is", () => {
  const { onDelete, box } = show();
  const now = vi.spyOn(performance, "now").mockReturnValue(0);
  fireEvent.pointerDown(box as HTMLElement, finger(0));
  now.mockReturnValue(holdMs + 10);
  fireEvent.pointerMove(box as HTMLElement, finger(-120));
  expect(box?.dataset.state).toBe("rest");
  fireEvent.pointerMove(box as HTMLElement, finger(-240));
  fireEvent.pointerUp(box as HTMLElement, finger(-240));
  now.mockRestore();
  expect(box?.dataset.state).toBe("rest");
  expect(onDelete).not.toHaveBeenCalled();
});

test("another action names its well and its button, as Restore in Recently Deleted", async () => {
  const onRestore = vi.fn();
  render(
    <SwipeDelete
      onDelete={onRestore}
      action={{
        label: "Restore",
        icon: "history",
        swipeTestId: "file-swipe-restore",
        buttonTestId: "file-restore",
      }}
    >
      <span>Row</span>
    </SwipeDelete>,
  );
  expect(screen.getByTestId("file-swipe-restore").textContent).toBe("Restore");
  await userEvent.click(screen.getByRole("button", { name: "Restore" }));
  expect(onRestore).toHaveBeenCalledOnce();
});
