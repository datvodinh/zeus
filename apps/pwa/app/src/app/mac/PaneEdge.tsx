import { type KeyboardEvent, type PointerEvent, useRef } from "react";
import { PANE } from "./pane.ts";
import { SIDE } from "./side.ts";

const edges = {
  pane: { cls: "pedge", label: "Resize the pane", testId: "pane-edge", grows: -1, ...PANE },
  side: { cls: "sedge", label: "Resize the sidebar", testId: "side-edge", grows: 1, ...SIDE },
};

/** A column's edge: a drag or the arrow keys resize the column, a double click sets it back to its own width.
 * `onDrag` moves the column as you go; `onDone` keeps where you left it. The pane grows leftward, the sidebar
 * rightward. */
export function PaneEdge({
  width,
  onDrag,
  onDone,
  of = "pane",
}: {
  width: number;
  onDrag: (width: number) => void;
  onDone: (width: number) => void;
  of?: keyof typeof edges;
}) {
  const edge = edges[of];
  const from = useRef<{ x: number; width: number } | null>(null);
  const at = (e: PointerEvent) =>
    from.current ? from.current.width + (e.clientX - from.current.x) * edge.grows : width;
  const end = (e: PointerEvent) => {
    if (!from.current) return;
    onDone(at(e));
    from.current = null;
  };
  const key = (e: KeyboardEvent) => {
    const step = e.key === "ArrowLeft" ? -16 : e.key === "ArrowRight" ? 16 : 0;
    if (!step) return;
    e.preventDefault();
    onDone(width + step * edge.grows);
  };
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- a window splitter is a focusable separator
    <div
      className={edge.cls}
      role="separator"
      aria-orientation="vertical"
      aria-label={edge.label}
      aria-valuenow={Math.round(width)}
      aria-valuemin={edge.min}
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
      onDoubleClick={() => onDone(edge.base)}
      onKeyDown={key}
      data-testid={edge.testId}
    />
  );
}
