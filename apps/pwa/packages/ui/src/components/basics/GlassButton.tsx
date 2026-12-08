import type { IconName } from "../../icons.ts";
import { cx } from "../../lib/cx.ts";
import { Icon } from "./Icon.tsx";

export function GlassButton({
  icon,
  prominent,
  label,
  onClick,
}: {
  icon: IconName;
  prominent?: boolean;
  label: string;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className={cx("gbtn glass", prominent && "prom")}
      aria-label={label}
      onClick={onClick}
    >
      <Icon name={icon} />
    </button>
  );
}
