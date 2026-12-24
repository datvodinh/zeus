import { type PointerEvent, type RefObject, useRef } from "react";

const FAR = 90;
const FAST = 0.7;

export function useDragDown(sheet: RefObject<HTMLElement | null>, onClose?: () => void) {
  const from = useRef<{ y: number; t: number } | null>(null);
  const move = (dy: number) => {
    sheet.current?.style.setProperty("translate", dy > 0 ? `0 ${dy}px` : "");
  };
  if (!onClose) return {};
  return {
    onPointerDown: (e: PointerEvent<HTMLElement>) => {
      if (e.pointerType === "mouse" || (e.target as HTMLElement).closest("button")) return;
      from.current = { y: e.clientY, t: performance.now() };
      e.currentTarget.setPointerCapture(e.pointerId);
    },
    onPointerMove: (e: PointerEvent<HTMLElement>) => {
      if (from.current) move(e.clientY - from.current.y);
    },
    onPointerUp: (e: PointerEvent<HTMLElement>) => {
      const f = from.current;
      from.current = null;
      if (!f) return;
      const dy = e.clientY - f.y;
      if (dy > FAR || (dy > 20 && dy / Math.max(1, performance.now() - f.t) > FAST)) onClose();
      else move(0);
    },
    onPointerCancel: () => {
      from.current = null;
      move(0);
    },
  };
}
