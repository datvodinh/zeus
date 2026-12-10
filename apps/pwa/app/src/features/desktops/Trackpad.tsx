import { useRef } from "react";
import { moveBy } from "./control.ts";

type Point = { x: number; y: number };

/** The room under the picture on a phone: one finger moves the cursor, a tap clicks where it is. */
export function Trackpad({
  size,
  at,
  onMove,
  onClick,
}: {
  size: { width: number; height: number };
  at: Point;
  /** Where the cursor is now; `end` when the finger lifts, which is when the desktop is told. */
  onMove: (p: Point, end: boolean) => void;
  onClick: () => void;
}) {
  const g = useRef<{ last: Point; start: Point; cur: Point } | null>(null);
  return (
    <div
      className="tpad"
      aria-label="Trackpad"
      role="group"
      onPointerDown={(e) => {
        const p = { x: e.clientX, y: e.clientY };
        g.current = { last: p, start: p, cur: at };
      }}
      onPointerMove={(e) => {
        const s = g.current;
        if (!s) return;
        const w = e.currentTarget.getBoundingClientRect().width;
        s.cur = moveBy(s.cur, { x: e.clientX - s.last.x, y: e.clientY - s.last.y }, w, size);
        s.last = { x: e.clientX, y: e.clientY };
        onMove(s.cur, false);
      }}
      onPointerUp={(e) => {
        const s = g.current;
        g.current = null;
        if (!s) return;
        if (Math.hypot(e.clientX - s.start.x, e.clientY - s.start.y) < 6) onClick();
        else onMove(s.cur, true);
      }}
      onPointerCancel={() => {
        g.current = null;
      }}
      data-testid="trackpad"
    />
  );
}
