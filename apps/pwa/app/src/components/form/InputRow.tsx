import type { HTMLInputAutoCompleteAttribute } from "react";

export function InputRow({
  label,
  value,
  onChange,
  placeholder,
  type = "text",
  mono,
  autoFocus,
  autoComplete,
  onEnter,
  onLeave,
  testId,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  type?: "text" | "password" | "email" | "number" | "url";
  mono?: boolean;
  autoFocus?: boolean;
  autoComplete?: HTMLInputAutoCompleteAttribute;
  onEnter?: () => void;
  onLeave?: () => void;
  testId?: string;
}) {
  return (
    <label className="k-in">
      <span>{label}</span>
      <input
        className={mono ? "val grow mono" : "val grow"}
        aria-label={label}
        type={type}
        value={value}
        placeholder={placeholder}
        autoComplete={autoComplete}
        spellCheck={false}
        autoFocus={autoFocus}
        onChange={(e) => onChange(e.target.value)}
        onBlur={onLeave}
        onKeyDown={(e) => {
          if (e.key !== "Enter" || !(onEnter ?? onLeave)) return;
          e.preventDefault();
          if (onEnter) onEnter();
          else e.currentTarget.blur();
        }}
        data-testid={testId}
      />
    </label>
  );
}
