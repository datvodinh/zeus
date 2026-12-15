import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { PaneEdge } from "./PaneEdge.tsx";

beforeEach(() => {
  Element.prototype.setPointerCapture = vi.fn();
});

function show(width = 450) {
  const onDrag = vi.fn<(w: number) => void>();
  const onDone = vi.fn<(w: number) => void>();
  render(<PaneEdge width={width} onDrag={onDrag} onDone={onDone} />);
  return { onDrag, onDone, edge: screen.getByRole("separator", { name: "Resize the pane" }) };
}

test("dragging the edge left widens the pane as you go, and letting go keeps the width", () => {
  const { onDrag, onDone, edge } = show();
  fireEvent.pointerDown(edge, { clientX: 800, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 740, pointerId: 1 });
  expect(onDrag).toHaveBeenLastCalledWith(510);
  fireEvent.pointerMove(edge, { clientX: 700, pointerId: 1 });
  expect(onDrag).toHaveBeenLastCalledWith(550);
  expect(onDone).not.toHaveBeenCalled();
  fireEvent.pointerUp(edge, { clientX: 700, pointerId: 1 });
  expect(onDone).toHaveBeenCalledWith(550);
});

test("dragging right narrows it; a pointer that only moves over the edge does nothing", () => {
  const { onDrag, onDone, edge } = show(500);
  fireEvent.pointerMove(edge, { clientX: 700 });
  fireEvent.pointerUp(edge, { clientX: 700 });
  expect(onDrag).not.toHaveBeenCalled();
  expect(onDone).not.toHaveBeenCalled();
  fireEvent.pointerDown(edge, { clientX: 800, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 860, pointerId: 1 });
  expect(onDrag).toHaveBeenLastCalledWith(440);
});

test("the arrow keys resize in steps of 16 and a double click goes back to 450", () => {
  const { onDone, edge } = show(500);
  fireEvent.keyDown(edge, { key: "ArrowLeft" });
  expect(onDone).toHaveBeenLastCalledWith(516);
  fireEvent.keyDown(edge, { key: "ArrowRight" });
  expect(onDone).toHaveBeenLastCalledWith(484);
  fireEvent.keyDown(edge, { key: "a" });
  expect(onDone).toHaveBeenCalledTimes(2);
  fireEvent.doubleClick(edge);
  expect(onDone).toHaveBeenLastCalledWith(450);
});

test("it says how wide the pane is", () => {
  const { edge } = show(512.3);
  expect(edge.getAttribute("aria-valuenow")).toBe("512");
  expect(edge.getAttribute("aria-valuemin")).toBe("360");
});
