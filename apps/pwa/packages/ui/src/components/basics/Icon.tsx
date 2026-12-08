import { type IconName, iconPaths } from "../../icons.ts";
import { cx } from "../../lib/cx.ts";

export function Icon({
  name,
  size,
  className,
}: {
  name: IconName;
  size?: "xs" | "s" | "l";
  className?: string;
}) {
  return (
    <svg
      className={cx("i", size, className)}
      viewBox="0 0 16 16"
      aria-hidden="true"
      style={name === "more" ? { strokeWidth: 2.6 } : undefined}
    >
      <path d={iconPaths[name]} />
    </svg>
  );
}
