import { useState } from "react";
import { plainTime, readTime } from "../../lib/format.ts";

export function TimeRow({
  label,
  value,
  onChange,
  testId,
}: {
  label: string;
  value: string;
  onChange: (time: string) => void;
  testId?: string;
}) {
  const [text, setText] = useState<string>();
  const leave = () => {
    const next = text === undefined ? undefined : readTime(text);
    if (next && next !== value) onChange(next);
    setText(undefined);
  };
  return (
    <label className="k-in">
      <span>{label}</span>
      <input
        className="val grow num"
        aria-label={label}
        value={text ?? plainTime(value)}
        inputMode="numeric"
        autoComplete="off"
        spellCheck={false}
        onFocus={(e) => e.target.select()}
        onChange={(e) => setText(e.target.value)}
        onBlur={leave}
        onKeyDown={(e) => {
          if (e.key !== "Enter") return;
          e.preventDefault();
          e.currentTarget.blur();
        }}
        data-testid={testId}
      />
      <input
        className="wheel"
        type="time"
        value={value}
        tabIndex={-1}
        aria-hidden="true"
        onChange={(e) => e.target.value && onChange(e.target.value)}
      />
    </label>
  );
}
