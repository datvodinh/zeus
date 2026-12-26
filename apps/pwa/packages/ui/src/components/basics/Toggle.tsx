import { cx } from "../../lib/cx.ts";

export function Toggle({
  on,
  onChange,
  label,
  disabled,
  testId,
}: {
  on: boolean;
  onChange?: (on: boolean) => void;
  label: string;
  disabled?: boolean;
  testId?: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      className={cx("toggle", on && "on")}
      onClick={(e) => {
        e.stopPropagation();
        onChange?.(!on);
      }}
      data-testid={testId}
    />
  );
}
