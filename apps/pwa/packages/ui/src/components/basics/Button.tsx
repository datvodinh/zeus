import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";

export function Button({
  children,
  onClick,
  main,
  clear,
  danger,
  wide,
  small,
  disabled,
  label,
  testId,
  type = "button",
  className,
}: {
  children: ReactNode;
  onClick?: () => void;
  main?: boolean;
  clear?: boolean;
  danger?: boolean;
  wide?: boolean;
  small?: boolean;
  disabled?: boolean;
  label?: string;
  testId?: string;
  type?: "button" | "submit";
  className?: string;
}) {
  return (
    <button
      type={type}
      className={cx(
        "btn press",
        main && "main",
        clear && "clear",
        danger && "red",
        wide && "wide",
        small && "s",
        className,
      )}
      aria-label={label}
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      {children}
    </button>
  );
}
