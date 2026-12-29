import { type CSSProperties, useLayoutEffect, useRef } from "react";
import { cx } from "../../lib/cx.ts";

/** One of a few, under a lens that slides. As `tabs` each name has the room of its own words, elsewhere all have the same. */
export function Segmented<T extends string>({
  options,
  value,
  onChange,
  label,
  testIds,
  place,
  names,
}: {
  options: readonly T[];
  value: T;
  onChange: (value: T) => void;
  label?: string;
  testIds?: (value: T) => string;
  place?: "top" | "wide" | "tabs";
  names?: (value: T) => string;
}) {
  const box = useRef<HTMLDivElement>(null);
  const at = Math.max(0, options.indexOf(value));
  useLayoutEffect(() => {
    const el = box.current;
    if (!el || place !== "tabs") return;
    const fit = () => {
      const on = el.querySelectorAll("button")[at];
      if (!on) return;
      el.style.setProperty("--x", `${on.offsetLeft}px`);
      el.style.setProperty("--wide", `${on.offsetWidth}px`);
    };
    fit();
    requestAnimationFrame(() => el.toggleAttribute("data-stands", true));
    if (typeof ResizeObserver === "undefined") return;
    const sized = new ResizeObserver(fit);
    sized.observe(el);
    return () => sized.disconnect();
  }, [at, place]);
  return (
    <div
      ref={box}
      className={cx(place !== "wide" && "glass", "seg", place)}
      role="tablist"
      aria-label={label}
      style={{ "--n": options.length, "--at": at } as CSSProperties}
    >
      <span className="lens" />
      {options.map((o) => (
        <button
          type="button"
          role="tab"
          aria-selected={o === value}
          key={o}
          onClick={() => onChange(o)}
          data-testid={testIds?.(o)}
        >
          {names?.(o) ?? o}
        </button>
      ))}
    </div>
  );
}
