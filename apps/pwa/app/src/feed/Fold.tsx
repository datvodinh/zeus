import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { folds as foldsAt } from "./briefFold.ts";

/** Words shown to a number of lines, fading into their bubble, with Show more under them; Show less folds them
 * again. Words that fit, or run a line or two over, are whole with no button. Opening and folding is a Move: the
 * box grows to the words' own height, which is why that height is kept. */
export function Fold({
  lines,
  className,
  testId,
  moreId,
  children,
}: {
  lines: number;
  className: string;
  testId: string;
  moreId: string;
  children: ReactNode;
}) {
  const text = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({ whole: 0, cap: 0 });
  const [open, setOpen] = useState(false);

  useLayoutEffect(() => {
    const el = text.current;
    if (!el) return;
    const measure = () => {
      const line = Number.parseFloat(getComputedStyle(el).lineHeight) || 24;
      const now = { whole: el.scrollHeight, cap: line * lines };
      setSize((was) => (was.whole === now.whole && was.cap === now.cap ? was : now));
    };
    measure();
    if (typeof ResizeObserver === "undefined") return;
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, [lines]);

  const folded = foldsAt(size.whole, size.cap);
  const cut = folded && !open;
  return (
    <>
      <div
        className={`${className} fold-text${folded ? " folds" : ""}${cut ? " cut" : ""}`}
        style={folded ? { maxHeight: cut ? size.cap : size.whole } : undefined}
        ref={text}
        data-testid={testId}
      >
        {children}
      </div>
      {folded && (
        <button
          type="button"
          className="fold-more"
          aria-expanded={open}
          data-testid={moreId}
          onClick={() => setOpen(!open)}
        >
          {open ? "Show less" : "Show more"}
        </button>
      )}
    </>
  );
}
