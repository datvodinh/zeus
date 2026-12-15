import { type KeyboardEvent, type PointerEvent, useRef } from "react";
import { PANE } from "./pane.ts";

/** The pane's left edge: a drag or the arrow keys resize the pane, a double click sets it back to 450.
 * `onDrag` moves the pane as you go; `onDone` keeps where you left it. */
export function PaneEdge({
  width,
  onDrag,
  onDone,
}: {
  width: number;
  onDrag: (width: number) => void;
  onDone: (width: number) => void;
}) {
  const from = useRef<{ x: number; width: number } | null>(null);
  const at = (e: PointerEvent) => (from.current ? from.current.width + from.current.x - e.clientX : width);
  const end = (e: PointerEvent) => {
    if (!from.current) return;
    onDone(at(e));
    from.current = null;
  };
  const key = (e: KeyboardEvent) => {
    const step = e.key === "ArrowLeft" ? 16 : e.key === "ArrowRight" ? -16 : 0;
    if (!step) return;
    e.preventDefault();
    onDone(width + step);
  };
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- a window splitter is a focusable separator
    <div
      className="pedge"
      role="separator"
      aria-orientation="vertical"
      aria-label="Resize the pane"
      aria-valuenow={Math.round(width)}
      aria-valuemin={PANE.min}
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- the splitter takes the arrow keys
      tabIndex={0}
      onPointerDown={(e) => {
        e.preventDefault();
        e.currentTarget.setPointerCapture(e.pointerId);
        from.current = { x: e.clientX, width };
      }}
      onPointerMove={(e) => from.current && onDrag(at(e))}
      onPointerUp={end}
      onPointerCancel={end}
      onDoubleClick={() => onDone(PANE.base)}
      onKeyDown={key}
      data-testid="pane-edge"
    />
  );
}
