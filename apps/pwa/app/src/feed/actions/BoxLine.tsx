import { Icon } from "@app/ui";
import type { ReactNode } from "react";

export function BoxLine({
  children,
  onCancel,
  testId,
  cancelId,
}: {
  children: ReactNode;
  onCancel: () => void;
  testId: string;
  cancelId?: string;
}) {
  return (
    <div className="quoted" data-testid={testId}>
      <span className="grow one">{children}</span>
      <button type="button" className="press" aria-label="Cancel" onClick={onCancel} data-testid={cancelId}>
        <Icon name="x" size={13} weight={2.6} />
      </button>
    </div>
  );
}
