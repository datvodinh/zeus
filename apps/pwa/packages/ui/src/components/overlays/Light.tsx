import { type ReactNode, useRef } from "react";
import { cx } from "../../lib/cx.ts";
import { useLeave } from "../../lib/useLeave.ts";
import { Button } from "../basics/Button.tsx";

export function Light({
  text,
  lead,
  action,
  onAction,
  at,
}: {
  text: string;
  lead?: ReactNode;
  action?: string;
  onAction?: () => void;
  at?: { x: number; low: number };
}) {
  const box = useRef<HTMLDivElement>(null);
  useLeave(box);
  return (
    <div
      ref={box}
      className={cx("glass light", !action && "plain", !!lead && "led")}
      style={at && { left: at.x, bottom: at.low }}
      role="status"
      data-testid="toast"
    >
      {lead}
      <span className="grow t-strong two">{text}</span>
      {action && (
        <Button small onClick={onAction}>
          {action}
        </Button>
      )}
    </div>
  );
}
