import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { PaneEdge } from "./PaneEdge.tsx";

beforeEach(() => {
  Element.prototype.setPointerCapture = vi.fn();
});

function show(width = 400) {
  const onDrag = vi.fn<(w: number) => void>();
  const onDone = vi.fn<(w: number) => void>();
  render(<PaneEdge width={width} onDrag={onDrag} onDone={onDone} />);
  return { onDrag, onDone, edge: screen.getByRole("separator", { name: "Resize the pane" }) };
}

test("dragging the edge left widens the pane as you go, and letting go keeps the width", () => {
  const { onDrag, onDone, edge } = show();
  fireEvent.pointerDown(edge, { clientX: 800, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 740, pointerId: 1 });
  expect(onDrag).toHaveBeenLastCalledWith(460);
  fireEvent.pointerMove(edge, { clientX: 700, pointerId: 1 });
  expect(onDrag).toHaveBeenLastCalledWith(500);
  expect(onDone).not.toHaveBeenCalled();
  fireEvent.pointerUp(edge, { clientX: 700, pointerId: 1 });
  expect(onDone).toHaveBeenCalledWith(500);
});

test("the arrow keys resize in steps of 16 and a double click goes back to 400", () => {
  const { onDone, edge } = show(500);
  fireEvent.keyDown(edge, { key: "ArrowLeft" });
  expect(onDone).toHaveBeenLastCalledWith(516);
  fireEvent.keyDown(edge, { key: "ArrowRight" });
  expect(onDone).toHaveBeenLastCalledWith(484);
  fireEvent.keyDown(edge, { key: "a" });
  expect(onDone).toHaveBeenCalledTimes(2);
  fireEvent.doubleClick(edge);
  expect(onDone).toHaveBeenLastCalledWith(400);
});

test("the sidebar's edge grows it rightward, and a double click goes back to 240", () => {
  const onDrag = vi.fn<(w: number) => void>();
  const onDone = vi.fn<(w: number) => void>();
  render(<PaneEdge of="side" width={240} onDrag={onDrag} onDone={onDone} />);
  const edge = screen.getByRole("separator", { name: "Resize the sidebar" });
  fireEvent.pointerDown(edge, { clientX: 240, pointerId: 1 });
  fireEvent.pointerMove(edge, { clientX: 290, pointerId: 1 });
  expect(onDrag).toHaveBeenLastCalledWith(290);
  fireEvent.pointerUp(edge, { clientX: 290, pointerId: 1 });
  expect(onDone).toHaveBeenLastCalledWith(290);
  fireEvent.keyDown(edge, { key: "ArrowRight" });
  expect(onDone).toHaveBeenLastCalledWith(256);
  fireEvent.doubleClick(edge);
  expect(onDone).toHaveBeenLastCalledWith(240);
});
