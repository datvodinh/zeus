import { type ReactNode, useRef, useState } from "react";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

const OPEN = 88;
const REST = 72;
const FLICK = 0.6;

/** An Inbox item you can delete (design system 64): dragged left on a touch screen it slides over Delete and past 40%
 * of its width, or on a flick, deletes; under a pointer a trash button covers its age. Deleted, it reads
 * "Deleted · Undo" until the app sends the delete. */
export function SwipeDelete({
  deleted,
  onDelete,
  onUndo,
  children,
}: {
  deleted: boolean;
  onDelete: () => void;
  onUndo: () => void;
  children: ReactNode;
}) {
  const [dx, setDx] = useState(0);
  const [dragging, setDragging] = useState(false);
  const drag = useRef<{ x: number; y: number; t: number; on: boolean; base: number } | null>(null);
  const moved = useRef(false);
  const box = useRef<HTMLDivElement>(null);

  if (deleted)
    return (
      <div className="swd-gone" data-testid="inbox-deleted">
        <span>Deleted</span>
        <span aria-hidden="true">·</span>
        <button type="button" onClick={onUndo} data-testid="inbox-undo">
          Undo
        </button>
      </div>
    );

  const remove = () => {
    setDx(0);
    onDelete();
  };
  const settle = (x: number, v: number) => {
    const w = box.current?.offsetWidth ?? 1;
    if (-x > w * 0.4 || v > FLICK) remove();
    else setDx(-x > REST ? -OPEN : 0);
  };
  return (
    <div
      ref={box}
      className={cx("swd", dx !== 0 && "open")}
      data-state={dx === 0 ? "rest" : "open"}
      onPointerDown={(e) => {
        if (e.pointerType === "mouse") return;
        drag.current = { x: e.clientX, y: e.clientY, t: performance.now(), on: false, base: dx };
        moved.current = false;
      }}
      onPointerMove={(e) => {
        const d = drag.current;
        if (!d) return;
        const mx = e.clientX - d.x;
        const my = e.clientY - d.y;
        if (!d.on) {
          if (Math.abs(my) > 10 && Math.abs(my) > Math.abs(mx)) {
            drag.current = null;
            return;
          }
          if (Math.abs(mx) < 10) return;
          d.on = true;
          moved.current = true;
          setDragging(true);
          e.currentTarget.setPointerCapture(e.pointerId);
        }
        setDx(Math.min(0, d.base + mx));
      }}
      onPointerUp={(e) => {
        const d = drag.current;
        drag.current = null;
        if (!d?.on) return;
        setTimeout(() => {
          moved.current = false;
        }, 0);
        setDragging(false);
        const x = Math.min(0, d.base + e.clientX - d.x);
        settle(x, (d.x - e.clientX) / Math.max(1, performance.now() - d.t));
      }}
      onPointerCancel={() => {
        drag.current = null;
        setDragging(false);
        setDx(0);
      }}
      onClickCapture={(e) => {
        if (moved.current) {
          moved.current = false;
          e.stopPropagation();
          e.preventDefault();
        } else if (dx !== 0 && !(e.target as HTMLElement).closest(".swd-well")) {
          e.stopPropagation();
          setDx(0);
        }
      }}
    >
      <div className="swd-well" aria-hidden={dx === 0}>
        <button type="button" tabIndex={-1} onClick={remove} data-testid="inbox-swipe-delete">
          <Icon name="trash" />
          Delete
        </button>
      </div>
      <div
        className={cx("swd-body", dragging && "drag")}
        style={dx ? { transform: `translateX(${dx}px)` } : undefined}
      >
        {children}
        <button
          type="button"
          className="swd-trash"
          aria-label="Delete"
          title="Delete"
          onClick={remove}
          data-testid="inbox-delete"
        >
          <Icon name="trash" size="s" />
        </button>
      </div>
    </div>
  );
}
