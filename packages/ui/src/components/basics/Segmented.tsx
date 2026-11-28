import { cx } from "../../lib/cx.ts";

export function Segmented({
  options,
  selected,
  onSelect,
  label,
}: {
  options: string[];
  selected: number;
  onSelect: (i: number) => void;
  label?: string;
}) {
  return (
    <div className="seg" role="tablist" aria-label={label}>
      {options.map((o, i) => (
        <span
          key={o}
          role="tab"
          tabIndex={0}
          aria-selected={i === selected}
          className={cx(i === selected && "on")}
          onClick={() => onSelect(i)}
          onKeyDown={(e) => (e.key === "Enter" || e.key === " ") && onSelect(i)}
        >
          {o}
        </span>
      ))}
    </div>
  );
}
