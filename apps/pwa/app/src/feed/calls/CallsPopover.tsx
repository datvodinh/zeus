import { type ReactNode, type RefObject, useEffect, useLayoutEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { place } from "./place.ts";

/** The arrow popover beside a group's line on a wide window: under the line, or over it when the line is low,
 * never over the composer. It follows the line as the feed scrolls and closes when the line leaves the feed. */
export function CallsPopover({
  anchor,
  width,
  onClose,
  children,
}: {
  anchor: RefObject<HTMLButtonElement | null>;
  width: number;
  onClose: () => void;
  children: ReactNode;
}) {
  const pop = useRef<HTMLDivElement>(null);
  const arrow = useRef<HTMLSpanElement>(null);
  const close = useRef(onClose);
  useEffect(() => {
    close.current = onClose;
  });
  useLayoutEffect(() => {
    const el = pop.current;
    const line = anchor.current;
    if (!el || !line) return;
    const apply = () => {
      const lr = line.getBoundingClientRect();
      const feed = line.closest(".feed")?.getBoundingClientRect();
      const composer = line.closest(".mchat")?.querySelector(".composer")?.getBoundingClientRect();
      const floor = composer?.height ? composer.top : innerHeight - 96;
      const ceil = feed?.height ? feed.top : 0;
      if (feed?.height && (lr.bottom < ceil + 6 || lr.top > floor - 24)) {
        close.current();
        return;
      }
      const w = Math.min(width, innerWidth - 28);
      el.style.width = `${w}px`;
      const head = el.querySelector<HTMLElement>(".chead")?.offsetHeight ?? 0;
      const inner = el.querySelector<HTMLElement>(".cin")?.offsetHeight ?? 0;
      const side = document.querySelector(".mside")?.getBoundingClientRect();
      const p = place({
        line: {
          top: lr.top,
          bottom: lr.bottom,
          left: lr.left + 9,
          textW: line.querySelector<HTMLElement>(".w")?.offsetWidth ?? 120,
        },
        natural: head + inner,
        width: w,
        win: { w: innerWidth, h: innerHeight },
        floor,
        ceil,
        minLeft: side && side.right > 0 ? side.right : 0,
      });
      el.style.top = `${p.top}px`;
      el.style.left = `${p.left}px`;
      el.style.height = `${p.height}px`;
      el.dataset.up = String(p.up);
      if (arrow.current) arrow.current.style.left = `${p.arrow}px`;
    };
    apply();
    const settle = requestAnimationFrame(() => el.classList.remove("np"));
    const inner = el.querySelector(".cin");
    const ro = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(apply);
    if (inner) ro?.observe(inner);
    const scrolled = (e: Event) => {
      if (!(e.target instanceof Node && el.contains(e.target))) apply();
    };
    window.addEventListener("resize", apply);
    window.addEventListener("scroll", scrolled, true);
    return () => {
      cancelAnimationFrame(settle);
      ro?.disconnect();
      window.removeEventListener("resize", apply);
      window.removeEventListener("scroll", scrolled, true);
    };
  }, [anchor, width]);
  useEffect(() => {
    const out = (e: PointerEvent) => {
      const t = e.target;
      if (!(t instanceof Node) || pop.current?.contains(t) || anchor.current?.contains(t)) return;
      close.current();
    };
    document.addEventListener("pointerdown", out, true);
    return () => document.removeEventListener("pointerdown", out, true);
  }, [anchor]);
  // Mounted on the app, not in the pane: the pane clips its own layer, and the glass would blur only half of what
  // a wide popover covers.
  return createPortal(
    <div
      className="cpop np"
      ref={pop}
      role="dialog"
      aria-label="Calls"
      data-testid="calls-panel"
      data-place="popover"
    >
      <span className="carr" ref={arrow} />
      {children}
    </div>,
    document.querySelector(".app") ?? document.body,
  );
}
