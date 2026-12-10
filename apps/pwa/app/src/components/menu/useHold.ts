import { type MouseEvent, type PointerEvent, useRef } from "react";
import { type MenuContent, openMenu } from "./menu.ts";

/** How long a finger rests on something before its menu opens, as the iPhone's hold. */
export const holdMs = 450;

/** The finger lifting after a hold is not a tap on what it held. A lift may make no click at all, so a tap on the
 * menu that opened (never under the finger) is always the person's own. */
function swallow(ev: Event) {
  if (ev.target instanceof Element && ev.target.closest("[role=menu]")) return;
  ev.preventDefault();
  ev.stopPropagation();
}

export interface HoldProps {
  onContextMenu: (e: MouseEvent<HTMLElement>) => void;
  onPointerDown: (e: PointerEvent<HTMLElement>) => void;
  onPointerMove: (e: PointerEvent<HTMLElement>) => void;
  onPointerUp: () => void;
  onPointerCancel: () => void;
  "data-hold": "";
}

/** Opens the glass menu by right-click, Control-click or the menu key, and by a finger's hold. `content` runs as it
 * opens, so it reads the latest state; null opens nothing. */
export function useHold(content: () => MenuContent | null): HoldProps {
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const start = useRef<{ x: number; y: number } | null>(null);
  const touch = useRef(false);
  const held = useRef(false);
  const cancel = () => {
    clearTimeout(timer.current);
    start.current = null;
  };
  const lift = () => {
    cancel();
    if (!held.current) return;
    held.current = false;
    window.addEventListener("click", swallow, { capture: true, once: true });
    setTimeout(() => window.removeEventListener("click", swallow, { capture: true }), 600);
  };
  const open = (el: HTMLElement, x: number, y: number, finger: boolean) => {
    const c = content();
    if (!c) return false;
    const anchor = el.getBoundingClientRect();
    // The menu key opens at the element, not at the window's corner.
    const keyed = !finger && x === 0 && y === 0;
    openMenu({ ...c, x: keyed ? anchor.left : x, y: keyed ? anchor.bottom : y, anchor, touch: finger });
    return true;
  };
  const fire = (el: HTMLElement) => {
    clearTimeout(timer.current);
    const at = start.current;
    start.current = null;
    // The finger may rest a long while after the menu opens: what its lift clicks is swallowed from the lift on.
    held.current = !!at && open(el, at.x, at.y, true);
  };
  return {
    "data-hold": "",
    onContextMenu: (e) => {
      if (touch.current) {
        // A long press the browser also reports as a right-click: the hold opens it, at once if it still waits.
        e.preventDefault();
        if (start.current) fire(e.currentTarget);
        return;
      }
      if (open(e.currentTarget, e.clientX, e.clientY, false)) {
        e.preventDefault();
        e.stopPropagation();
      }
    },
    onPointerDown: (e) => {
      touch.current = e.pointerType !== "mouse";
      if (!touch.current) return;
      e.stopPropagation();
      const el = e.currentTarget;
      start.current = { x: e.clientX, y: e.clientY };
      clearTimeout(timer.current);
      timer.current = setTimeout(() => fire(el), holdMs);
    },
    onPointerMove: (e) => {
      const at = start.current;
      if (at && Math.hypot(e.clientX - at.x, e.clientY - at.y) > 10) cancel();
    },
    onPointerUp: lift,
    onPointerCancel: () => {
      cancel();
      held.current = false;
    },
  };
}
