import { cx } from "../../lib/cx.ts";
import { Toggle } from "../basics/Toggle.tsx";

export function ScheduleRow({
  name,
  nextRun,
  lastResult,
  on,
  selected,
  onToggle,
  onClick,
}: {
  name: string;
  nextRun: string;
  lastResult: string;
  on: boolean;
  selected?: boolean;
  onToggle: (on: boolean) => void;
  onClick: () => void;
}) {
  return (
    <div
      role="button"
      tabIndex={0}
      className={cx("mrow", selected && "on")}
      onClick={onClick}
      onKeyDown={(e) => e.key === "Enter" && onClick()}
      data-testid="schedule-row"
    >
      <div className="col sp" style={{ minWidth: 0 }}>
        <b>{name}</b>
        <small>{[nextRun, lastResult].filter(Boolean).join(" · ")}</small>
      </div>
      <span onClick={(e) => e.stopPropagation()} onKeyDown={(e) => e.stopPropagation()}>
        <Toggle on={on} onChange={onToggle} label={`${name} on`} />
      </span>
    </div>
  );
}
