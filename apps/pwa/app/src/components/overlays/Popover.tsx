import { onTop, useLeave } from "@app/ui";
import { type CSSProperties, type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useHeight } from "../../hooks/page/useHeight.ts";
import { rootZoom } from "../../lib/window/textSize.ts";

const EDGE = 12;
const UNDER = 6;

export function Popover({
  from,
  label,
  onClose,
  width = 340,
  testId,
  children,
}: {
  from: HTMLElement | SVGElement;
  label: string;
  onClose: () => void;
  width?: number;
  testId?: string;
  children: ReactNode;
}) {
  const box = useRef<HTMLDivElement>(null);
  const [at, setAt] = useState<CSSProperties>();
  const { ref: body, height } = useHeight();
  useLeave(box, 160);
  useLayoutEffect(() => {
    const fit = () => {
      const el = box.current;
      if (!el) return;
      const z = rootZoom();
      const r = from.getBoundingClientRect();
      const [left, top, bottom] = [r.left / z, r.top / z, r.bottom / z];
      const [vw, vh] = [window.innerWidth / z, window.innerHeight / z];
      const below = vh - bottom - UNDER - EDGE;
      const above = top - UNDER - EDGE;
      const x = Math.max(EDGE, Math.min(left, vw - width - EDGE));
      const up = el.scrollHeight > below && above > below;
      const y = up ? { bottom: vh - top + UNDER } : { top: bottom + UNDER };
      const origin = `${Math.round(left + r.width / z / 2 - x)}px ${up ? "100%" : "0"}`;
      setAt({ left: x, width, ...y, maxHeight: up ? above : below, transformOrigin: origin });
    };
    fit();
    window.addEventListener("resize", fit);
    return () => window.removeEventListener("resize", fit);
  }, [from, width]);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented || !onTop(box.current)) return;
      e.preventDefault();
      onClose();
      from.focus({ preventScroll: true });
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [from, onClose]);
  return createPortal(
    <>
      <div className="dim clear pops" aria-hidden="true" onPointerDown={onClose} data-testid="popover-dim" />
      <div
        ref={box}
        className="glass pop"
        role="dialog"
        aria-label={label}
        style={at ? { ...at, height } : { visibility: "hidden", width }}
        data-testid={testId}
      >
        <div ref={body} className="pbody">
          {children}
        </div>
      </div>
    </>,
    document.body,
  );
}
