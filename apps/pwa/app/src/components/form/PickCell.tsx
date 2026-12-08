import type { ReactNode } from "react";
import { Check } from "./Check.tsx";

/** A cell that picks one option (check mark on the right). */
export function PickCell({
  label,
  on,
  onPick,
  testId,
}: {
  label: ReactNode;
  on: boolean;
  onPick: () => void;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className="mcell"
      role="radio"
      aria-checked={on}
      onClick={onPick}
      data-testid={testId}
      style={{ width: "100%", textAlign: "left" }}
    >
      <span>{label}</span>
      <Check on={on} />
    </button>
  );
}
