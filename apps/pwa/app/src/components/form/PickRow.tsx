import { cx, Icon } from "@app/ui";
import type { ReactNode } from "react";

export function PickRow({
  label,
  sub,
  lead,
  on,
  onPick,
  model,
  testId,
}: {
  label: ReactNode;
  sub?: ReactNode;
  lead?: ReactNode;
  on: boolean;
  onPick: () => void;
  model?: string;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className={cx("k-pick", on && "k-on")}
      role="radio"
      aria-checked={on}
      onClick={onPick}
      data-model={model}
      data-testid={testId}
    >
      {lead}
      <span className="grow">
        <span className="one block">{label}</span>
        {sub && <span className="t-sub t2 block">{sub}</span>}
      </span>
      {on && <Icon name="check" size={16} weight={2.5} />}
    </button>
  );
}
