import { cx } from "@app/ui";
import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { folds } from "../briefFold.ts";

export function Folded({
  lines,
  testId,
  moreId,
  children,
}: {
  lines: number;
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
  const long = folds(size.whole, size.cap);
  const cut = long && !open;
  return (
    <>
      <div
        ref={text}
        className={cx(long && "folds", cut && "clip")}
        style={long ? { maxHeight: cut ? size.cap : size.whole } : undefined}
        data-testid={testId}
      >
        {children}
      </div>
      {long && (
        <button
          type="button"
          className="fold"
          aria-expanded={open}
          onClick={(e) => {
            unfolding(e.currentTarget);
            setOpen(!open);
          }}
          data-testid={moreId}
        >
          {open ? "Less" : "More"}
        </button>
      )}
    </>
  );
}
