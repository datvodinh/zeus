import { type PointerEvent, useEffect, useRef } from "react";
import { moveBy, type Point } from "./control.ts";

const HOLD = 500;
const SLIP = 6;
const NOTCH = 14;

interface Grip {
  start: Point;
  last: Point;
  cur: Point;
  still: boolean;
  done: boolean;
}

export function Hand({
  size,
  at,
  onMove,
  onClick,
  onRightClick,
  onScroll,
}: {
  size: { width: number; height: number };
  at: Point;
  onMove: (p: Point, end: boolean) => void;
  onClick: () => void;
  onRightClick: () => void;
  onScroll: (dy: number) => void;
}) {
  const grip = useRef<Grip | null>(null);
  const fingers = useRef(new Map<number, number>());
  const wheel = useRef<{ y: number; left: number } | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const middle = () => {
    const all = [...fingers.current.values()];
    return all.reduce((sum, y) => sum + y, 0) / all.length;
  };
  const down = (e: PointerEvent) => {
    fingers.current.set(e.pointerId, e.clientY);
    clearTimeout(timer.current);
    if (fingers.current.size > 1) {
      grip.current = null;
      wheel.current = { y: middle(), left: 0 };
      return;
    }
    const p = { x: e.clientX, y: e.clientY };
    const g: Grip = { start: p, last: p, cur: at, still: true, done: false };
    grip.current = g;
    timer.current = setTimeout(() => {
      if (grip.current !== g || !g.still) return;
      g.done = true;
      onRightClick();
    }, HOLD);
  };
  const move = (e: PointerEvent<HTMLDivElement>) => {
    if (!fingers.current.has(e.pointerId)) return;
    fingers.current.set(e.pointerId, e.clientY);
    const w = wheel.current;
    if (w) {
      const y = middle();
      w.left += w.y - y;
      w.y = y;
      const turns = Math.trunc(w.left / NOTCH);
      if (turns) {
        w.left -= turns * NOTCH;
        onScroll(turns);
      }
      return;
    }
    const g = grip.current;
    if (!g || g.done) return;
    if (Math.hypot(e.clientX - g.start.x, e.clientY - g.start.y) >= SLIP) g.still = false;
    const wide = e.currentTarget.getBoundingClientRect().width;
    g.cur = moveBy(g.cur, { x: e.clientX - g.last.x, y: e.clientY - g.last.y }, wide, size);
    g.last = { x: e.clientX, y: e.clientY };
    if (!g.still) onMove(g.cur, false);
  };
  const lift = (e: PointerEvent, counts: boolean) => {
    fingers.current.delete(e.pointerId);
    clearTimeout(timer.current);
    const g = grip.current;
    grip.current = null;
    if (fingers.current.size === 0) wheel.current = null;
    if (!g || g.done || !counts) return;
    if (g.still) onClick();
    else onMove(g.cur, true);
  };
  return (
    <div
      className="hand"
      role="group"
      aria-label="Trackpad"
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={(e) => lift(e, true)}
      onPointerCancel={(e) => lift(e, false)}
      data-testid="trackpad"
    />
  );
}
