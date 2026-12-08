import type { ReactNode } from "react";

export function InboxGroup({
  title,
  onApproveAll,
  children,
}: {
  title: string;
  onApproveAll?: () => void;
  children: ReactNode;
}) {
  return (
    <div data-testid={`inbox-group-${title.toLowerCase().replaceAll(/\s/g, "-")}`}>
      <div className="ihd">
        {title}
        {onApproveAll && (
          <button type="button" className="ihd-a" onClick={onApproveAll}>
            Approve All
          </button>
        )}
      </div>
      <div className="igrp">{children}</div>
    </div>
  );
}
