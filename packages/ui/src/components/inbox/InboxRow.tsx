import { cx } from "../../lib/cx.ts";

export function InboxRow({
  project,
  thread,
  action,
  actionMono,
  consequence,
  age,
  selected,
  open,
  onClick,
}: {
  project: string;
  thread: string;
  action: string;
  actionMono?: boolean;
  consequence: string;
  age: string;
  selected?: boolean;
  open?: { label: string; onClick: () => void };
  onClick?: () => void;
}) {
  return (
    // biome-ignore lint/a11y/useSemanticElements: a row holds a nested Open button
    <div
      role="button"
      tabIndex={0}
      className={cx("irow", selected && "on")}
      onClick={onClick}
      onKeyDown={(e) => e.key === "Enter" && onClick?.()}
      data-testid="inbox-row"
    >
      <div className="m">
        <span>{[project, thread].filter(Boolean).join(" · ")}</span>
        {!open && <span>{age}</span>}
      </div>
      <div className={cx("a", actionMono && "mono")}>{action}</div>
      <div className={cx("c", actionMono === false && "", consequence.match(/^[A-Z0-9-]{4,}$/) && "mono")}>
        {consequence}
      </div>
      {open && (
        <button
          type="button"
          className="mbtn open"
          onClick={(e) => {
            e.stopPropagation();
            open.onClick();
          }}
        >
          {open.label}
        </button>
      )}
    </div>
  );
}
