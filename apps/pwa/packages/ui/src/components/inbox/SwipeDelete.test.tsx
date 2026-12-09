import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeAll, expect, test, vi } from "vitest";
import { SwipeDelete } from "./SwipeDelete.tsx";

beforeAll(() => {
  HTMLElement.prototype.setPointerCapture = () => {};
});

function show(over: { deleted?: boolean; width?: number } = {}) {
  const onDelete = vi.fn();
  const onUndo = vi.fn();
  const onOpen = vi.fn();
  render(
    <SwipeDelete deleted={over.deleted ?? false} onDelete={onDelete} onUndo={onUndo}>
      <button type="button" onClick={onOpen}>
        Row
      </button>
    </SwipeDelete>,
  );
  const box = document.querySelector<HTMLElement>(".swd");
  if (box) Object.defineProperty(box, "offsetWidth", { value: over.width ?? 400 });
  return { onDelete, onUndo, onOpen, box };
}

const body = () => document.querySelector(".swd-body") as HTMLElement;

function drag(el: HTMLElement, dx: number, ms = 400, dy = 0) {
  const now = vi.spyOn(performance, "now").mockReturnValue(0);
  fireEvent.pointerDown(el, { pointerType: "touch", clientX: 300, clientY: 100, pointerId: 1 });
  fireEvent.pointerMove(el, {
    pointerType: "touch",
    clientX: 300 + dx / 2,
    clientY: 100 + dy / 2,
    pointerId: 1,
  });
  fireEvent.pointerMove(el, { pointerType: "touch", clientX: 300 + dx, clientY: 100 + dy, pointerId: 1 });
  now.mockReturnValue(ms);
  fireEvent.pointerUp(el, { pointerType: "touch", clientX: 300 + dx, clientY: 100 + dy, pointerId: 1 });
  now.mockRestore();
}

test("the trash button deletes", async () => {
  const { onDelete } = show();
  await userEvent.click(screen.getByTestId("inbox-delete"));
  expect(onDelete).toHaveBeenCalledOnce();
});

test("a long swipe left deletes and the row's own tap does not fire", () => {
  const { onDelete, onOpen, box } = show();
  drag(box as HTMLElement, -200);
  fireEvent.click(screen.getByText("Row"));
  expect(onDelete).toHaveBeenCalledOnce();
  expect(onOpen).not.toHaveBeenCalled();
});

test("a quick flick deletes even when short", () => {
  const { onDelete, box } = show();
  drag(box as HTMLElement, -90, 100);
  expect(onDelete).toHaveBeenCalledOnce();
});

test("a slow half swipe rests open on Delete, which deletes when tapped", async () => {
  const { onDelete, box } = show();
  drag(box as HTMLElement, -100);
  expect(onDelete).not.toHaveBeenCalled();
  expect(box?.dataset.state).toBe("open");
  expect(body().style.transform).toBe("translateX(-88px)");
  await userEvent.click(screen.getByTestId("inbox-swipe-delete"));
  expect(onDelete).toHaveBeenCalledOnce();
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

test("a mouse drag is not a swipe", () => {
  const { onDelete, box } = show();
  const el = box as HTMLElement;
  fireEvent.pointerDown(el, { pointerType: "mouse", clientX: 300, clientY: 0 });
  fireEvent.pointerMove(el, { pointerType: "mouse", clientX: 0, clientY: 0 });
  fireEvent.pointerUp(el, { pointerType: "mouse", clientX: 0, clientY: 0 });
  expect(onDelete).not.toHaveBeenCalled();
});

test("deleted, it is one line with Undo in place of the row", async () => {
  const { onUndo } = show({ deleted: true });
  expect(screen.queryByText("Row")).toBeNull();
  expect(screen.getByTestId("inbox-deleted").textContent).toBe("Deleted·Undo");
  await userEvent.click(screen.getByTestId("inbox-undo"));
  expect(onUndo).toHaveBeenCalledOnce();
});
