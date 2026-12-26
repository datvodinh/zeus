import { holdMs } from "@app/ui";
import { type MouseEvent, type PointerEvent, useRef } from "react";
import { type MenuContent, openMenu } from "./menu.ts";

const taken = new WeakSet<Event>();

function swallow(ev: Event) {
  if (ev.target instanceof Element && ev.target.closest("[role^=menu]")) return;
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

export function useHold(content: (el: HTMLElement) => MenuContent | null): HoldProps {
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
    const c = content(el);
    if (!c) return false;
    const anchor = el.getBoundingClientRect();
    const keyed = !finger && x === 0 && y === 0;
    openMenu({
      ...c,
      x: keyed ? anchor.left : x,
      y: keyed ? anchor.bottom : y,
      anchor,
      touch: finger,
      lit: el,
      round: getComputedStyle(el).borderTopLeftRadius,
    });
    return true;
  };
  const fire = (el: HTMLElement) => {
    clearTimeout(timer.current);
    const at = start.current;
    start.current = null;
    held.current = !!at && open(el, at.x, at.y, true);
  };
  return {
    "data-hold": "",
    onContextMenu: (e) => {
      if (touch.current) {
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
      if (!touch.current || taken.has(e.nativeEvent)) return;
      taken.add(e.nativeEvent);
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
