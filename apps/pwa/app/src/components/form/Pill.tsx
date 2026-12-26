import { Icon } from "@app/ui";
import type { MouseEvent, ReactNode, Ref } from "react";

export function Pill({
  ref,
  children,
  label,
  open,
  waits,
  onClick,
  disabled,
  testId,
}: {
  ref?: Ref<HTMLButtonElement>;
  children: ReactNode;
  label?: string;
  open?: boolean;
  waits?: boolean;
  onClick: (e: MouseEvent<HTMLButtonElement>) => void;
  disabled?: boolean;
  testId?: string;
}) {
  return (
    <button
      ref={ref}
      type="button"
      className={waits ? "press pill waits" : "press pill"}
      aria-haspopup="dialog"
      aria-expanded={open}
      aria-label={label}
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      <span className="one">{children}</span>
      <Icon name="chevD" size={10} weight={2.8} />
    </button>
  );
}
