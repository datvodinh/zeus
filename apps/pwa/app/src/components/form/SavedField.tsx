import { cx } from "@app/ui";
import { useState } from "react";
import { InputRow } from "./InputRow.tsx";

function useSaved(value: string, onSave: (text: string) => void, needed = false) {
  const [text, setText] = useState(value);
  const [seen, setSeen] = useState(value);
  if (seen !== value) {
    setSeen(value);
    setText(value);
  }
  const save = () => {
    const next = text.trim();
    if (next === value.trim()) return;
    if (needed && !next) setText(value);
    else onSave(next);
  };
  return { text, setText, save };
}

export function SavedRow({
  label,
  value,
  onSave,
  needed,
  max,
  placeholder,
  testId,
}: {
  label: string;
  value: string;
  onSave: (text: string) => void;
  needed?: boolean;
  max?: number;
  placeholder?: string;
  testId?: string;
}) {
  const { text, setText, save } = useSaved(value, onSave, needed);
  return (
    <InputRow
      label={label}
      value={text}
      onChange={(v) => setText(max ? v.slice(0, max) : v)}
      onLeave={save}
      placeholder={placeholder}
      testId={testId}
    />
  );
}

export function SavedTitle({
  label,
  value,
  onSave,
  testId,
}: {
  label: string;
  value: string;
  onSave: (text: string) => void;
  testId?: string;
}) {
  const { text, setText, save } = useSaved(value, onSave, true);
  return (
    <input
      className="t-title title-in"
      aria-label={label}
      value={text}
      spellCheck={false}
      onChange={(e) => setText(e.target.value)}
      onBlur={save}
      onKeyDown={(e) => {
        if (e.key === "Enter") e.currentTarget.blur();
      }}
      data-testid={testId}
    />
  );
}

export function SavedWords({
  label,
  value,
  onSave,
  needed,
  max,
  placeholder = label,
  mono,
  testId,
}: {
  label: string;
  value: string;
  onSave: (text: string) => void;
  needed?: boolean;
  max?: number;
  placeholder?: string;
  mono?: boolean;
  testId?: string;
}) {
  const { text, setText, save } = useSaved(value, onSave, needed);
  return (
    <textarea
      className={cx("field grows", mono && "mono")}
      rows={3}
      aria-label={label}
      placeholder={placeholder}
      maxLength={max}
      value={text}
      onChange={(e) => setText(e.target.value)}
      onBlur={save}
      data-testid={testId}
    />
  );
}
