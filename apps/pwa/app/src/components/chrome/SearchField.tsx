import { Icon } from "@app/ui";
import type { KeyboardEvent } from "react";

export function SearchField({
  value,
  onChange,
  placeholder = "Search",
  autoFocus,
  onKeyDown,
  testId,
}: {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  autoFocus?: boolean;
  onKeyDown?: (e: KeyboardEvent) => void;
  testId?: string;
}) {
  return (
    <label className="hunt">
      <Icon name="search" size={16} />
      <input
        aria-label={placeholder}
        placeholder={placeholder}
        value={value}
        autoFocus={autoFocus}
        spellCheck={false}
        autoComplete="off"
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={onKeyDown}
        data-testid={testId}
      />
    </label>
  );
}
