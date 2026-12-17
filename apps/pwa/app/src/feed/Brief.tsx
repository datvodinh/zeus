import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { briefFolds, briefLines } from "./briefFold.ts";

/** The coordinator's brief in its gray bubble (design system 67). A long one shows six lines, fading into the
 * bubble, with Show more under them; Show less folds it again. One that fits, or is a line or two over, is whole. */
export function Brief({ label, children }: { label?: string; children: ReactNode }) {
  const text = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({ whole: 0, cap: 0 });
  const [open, setOpen] = useState(false);

  useLayoutEffect(() => {
    const el = text.current;
    if (!el) return;
    const measure = () => {
      const line = Number.parseFloat(getComputedStyle(el).lineHeight) || 24;
      const now = { whole: el.scrollHeight, cap: line * briefLines };
      setSize((was) => (was.whole === now.whole && was.cap === now.cap ? was : now));
    };
    measure();
    if (typeof ResizeObserver === "undefined") return;
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, []);

  const folds = briefFolds(size.whole, size.cap);
  const cut = folds && !open;
  return (
    <div className="cbub" data-testid="thread-brief">
      {label && <div className="cbub-label">{label}</div>}
      <div
        className={cut ? "ctext brief-text cut" : "ctext brief-text"}
        style={cut ? { maxHeight: size.cap } : undefined}
        ref={text}
        data-testid="brief-text"
      >
        {children}
      </div>
      {folds && (
        <button
          type="button"
          className="brief-more"
          aria-expanded={open}
          data-testid="brief-more"
          onClick={() => setOpen(!open)}
        >
          {open ? "Show less" : "Show more"}
        </button>
      )}
    </div>
  );
}
