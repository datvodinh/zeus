import { Icon } from "@app/ui";
import { type KeyboardEvent, useRef } from "react";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { openMenu, toggles } from "../menu/menu.ts";

export interface Choice<T extends string = string> {
  value: T;
  label: string;
  disabled?: boolean;
}

const MOST = 24;
const opens = new Set([" ", "Enter", "ArrowDown", "ArrowUp"]);

export function Popup<T extends string>({
  value,
  options,
  onChange,
  label,
  testId,
}: {
  value: T;
  options: Choice<T>[];
  onChange: (v: T) => void;
  label: string;
  testId?: string;
}) {
  const desk = useWideWindow();
  const box = useRef<HTMLSpanElement>(null);
  const mouse = useRef(false);
  const menus = desk && options.length <= MOST;
  const open = () => {
    const from = box.current;
    if (!from || !toggles(from)) return;
    openMenu({
      from,
      label,
      items: options.map((o) => ({
        label: o.label,
        on: o.value === value,
        disabled: o.disabled,
        onSelect: () => onChange(o.value),
      })),
    });
  };
  return (
    <span className="popup val" ref={box}>
      <span className="one">{options.find((o) => o.value === value)?.label ?? value}</span>
      <Icon name="updown" size={11} className="ud" />
      <select
        aria-label={label}
        value={value}
        onChange={(e) => onChange(e.target.value as T)}
        onPointerDown={(e) => {
          mouse.current = e.pointerType === "mouse";
        }}
        onMouseDown={(e) => {
          if (!menus || !mouse.current || e.button !== 0) return;
          e.preventDefault();
          e.currentTarget.focus();
          open();
        }}
        onKeyDown={(e: KeyboardEvent) => {
          if (!menus || !opens.has(e.key)) return;
          e.preventDefault();
          open();
        }}
        data-testid={testId}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value} disabled={o.disabled}>
            {o.label}
          </option>
        ))}
      </select>
    </span>
  );
}
