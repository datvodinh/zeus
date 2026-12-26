import { type IconName, icons } from "../../icons.ts";
import { cx } from "../../lib/cx.ts";

export function Icon({
  name,
  size,
  weight,
  className,
}: {
  name: IconName;
  size?: number;
  weight?: number;
  className?: string;
}) {
  const { line, solid } = icons[name];
  const style: Record<string, string | number> = {};
  if (size) style["--i"] = `${size}px`;
  if (weight) style.strokeWidth = weight;
  else if (size && size <= 15) style.strokeWidth = size <= 12 ? 2.8 : 2.4;
  return (
    <svg className={cx("i", className)} viewBox="0 0 24 24" aria-hidden="true" style={style}>
      {line && <path d={line} />}
      {solid && <path d={solid} fill="currentColor" stroke="none" fillRule="evenodd" />}
    </svg>
  );
}
