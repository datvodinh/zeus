import { cx } from "@app/ui";
import type { ReactNode } from "react";

interface SideItemProps {
  title: string;
  line?: string;
  lead?: ReactNode;
  tail?: ReactNode;
  on: boolean;
  onClick: () => void;
  testId?: string;
}

/** A row of a list beside the strip: what it is and a line about it, as high as a project's. */
export function SideItem({ title, line, lead, tail, on, onClick, testId }: SideItemProps) {
  return (
    <button
      type="button"
      className={cx("prow", on && "on")}
      aria-current={on || undefined}
      onClick={onClick}
      data-testid={testId}
    >
      {lead && <span className="lead">{lead}</span>}
      <span className="words2">
        <span className="t-strong one">{title}</span>
        {line && <span className="t-sub t2 one">{line}</span>}
      </span>
      {tail}
    </button>
  );
}
