import { cx } from "@app/ui";
import type { ReactNode } from "react";

interface SideItemProps {
  title: string;
  line?: string;
  more?: string;
  lead?: ReactNode;
  tail?: ReactNode;
  on: boolean;
  onClick: () => void;
  testId?: string;
}

/** A row of a list beside the strip: what it is, and a line or two about it. */
export function SideItem({ title, line, more, lead, tail, on, onClick, testId }: SideItemProps) {
  return (
    <button
      type="button"
      className={cx("irow", on && "on")}
      aria-current={on || undefined}
      onClick={onClick}
      data-testid={testId}
    >
      {lead && <span className="lead">{lead}</span>}
      <span className="words2">
        <span className="t-strong one">{title}</span>
        {line && <span className="t-sub t2 one">{line}</span>}
        {more && <span className="t-sub t3 one num">{more}</span>}
      </span>
      {tail}
    </button>
  );
}
