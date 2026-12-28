import type { CSSProperties } from "react";
import { cx } from "../../lib/cx.ts";

/** One of a few. As `tabs` its names stand in a bar as plain words, elsewhere they share a lens that slides. */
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
  const tabs = place === "tabs";
  const at = Math.max(0, options.indexOf(value));
  return (
    <div
      className={cx(!tabs && place !== "wide" && "glass", tabs ? "tabs-in" : cx("seg", place))}
      role="tablist"
      aria-label={label}
      style={{ "--n": options.length, "--at": at } as CSSProperties}
    >
      {!tabs && <span className="lens" />}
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
