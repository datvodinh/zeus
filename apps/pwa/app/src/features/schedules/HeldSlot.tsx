import type { Schedule } from "@app/protocol";
import type { ReactNode } from "react";
import { scheduleMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { useClient } from "../../hooks/useClient.ts";

export function HeldSlot({
  s,
  after,
  className,
  onClick,
  testId,
  children,
}: {
  s: Schedule;
  after: () => void;
  className: string;
  onClick: () => void;
  testId: string;
  children: ReactNode;
}) {
  const c = useClient();
  const hold = useHold(() => (s.state === "pending_approval" ? null : scheduleMenu(c, s, after)));
  return (
    <button
      {...hold}
      type="button"
      className={className}
      onClick={onClick}
      data-testid={testId}
      data-state={s.state}
    >
      {children}
    </button>
  );
}
