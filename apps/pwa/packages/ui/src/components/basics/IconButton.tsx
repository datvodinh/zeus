import type { MouseEvent, ReactNode } from "react";
import type { IconName } from "../../icons.ts";
import { cx } from "../../lib/cx.ts";
import { Icon } from "./Icon.tsx";

export interface IconButtonProps {
  icon: IconName;
  label: string;
  hint?: string;
  onClick?: (e: MouseEvent<HTMLButtonElement>) => void;
  size?: number;
  weight?: number;
  glass?: boolean;
  on?: boolean;
  disabled?: boolean;
  testId?: string;
  className?: string;
  children?: ReactNode;
}

export function IconButton({
  icon,
  label,
  hint,
  onClick,
  size,
  weight,
  glass,
  on,
  disabled,
  testId,
  className,
  children,
}: IconButtonProps) {
  return (
    <button
      type="button"
      className={cx(glass && "glass", "ib press", on && "on", className)}
      aria-label={label}
      aria-pressed={on}
      title={hint ?? label}
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      <Icon name={icon} size={size} weight={weight} />
      {children}
    </button>
  );
}
