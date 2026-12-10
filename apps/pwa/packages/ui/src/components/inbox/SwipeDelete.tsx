import { type ReactNode, useRef, useState } from "react";
import type { IconName } from "../../icons.ts";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

/** What the swipe does: Delete in the Inbox, Restore in Recently Deleted. */
export interface SwipeAction {
  label: string;
  icon: IconName;
  swipeTestId: string;
  buttonTestId: string;
}

const deleteAction: SwipeAction = {
  label: "Delete",
  icon: "trash",
  swipeTestId: "inbox-swipe-delete",
  buttonTestId: "inbox-delete",
};

const OPEN = 88;
const REST = 72;
const FLICK = 0.6;

/** An Inbox row you can delete (design system 64): dragged left on a touch screen it slides over the red Delete and
 * past 40% of its width, or on a flick, deletes; under a pointer a trash button covers its age. The row then leaves the
 * list and the toast offers Undo. */
export function SwipeDelete({
  onDelete,
  children,
  action = deleteAction,
}: {
  onDelete: () => void;
  children: ReactNode;
  action?: SwipeAction;
}) {
  const [dx, setDx] = useState(0);
  const [dragging, setDragging] = useState(false);
  const drag = useRef<{ x: number; y: number; t: number; on: boolean; base: number } | null>(null);
  const moved = useRef(false);
  const box = useRef<HTMLDivElement>(null);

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
        <button type="button" tabIndex={-1} onClick={remove} data-testid={action.swipeTestId}>
          <Icon name={action.icon} />
          {action.label}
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
          aria-label={action.label}
          title={action.label}
          onClick={remove}
          data-testid={action.buttonTestId}
        >
          <Icon name={action.icon} size="s" />
        </button>
      </div>
    </div>
  );
}
