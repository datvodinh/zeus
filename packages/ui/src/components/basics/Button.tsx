import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";

export function Button({
  label,
  variant = "secondary",
  size = "regular",
  onClick,
  disabled,
  type = "button",
  className,
  testId,
}: {
  label: ReactNode;
  variant?: "primary" | "secondary" | "destructive";
  size?: "regular" | "large";
  onClick?: () => void;
  disabled?: boolean;
  type?: "button" | "submit";
  className?: string;
  testId?: string;
}) {
  return (
    <button
      type={type}
      data-testid={testId}
      className={cx(
        "mbtn",
        variant === "primary" && "pri",
        variant === "destructive" && "dest",
        size === "large" && "lg",
        className,
      )}
      onClick={onClick}
      disabled={disabled}
      style={disabled ? { opacity: 0.4 } : undefined}
    >
      {label}
    </button>
  );
}
