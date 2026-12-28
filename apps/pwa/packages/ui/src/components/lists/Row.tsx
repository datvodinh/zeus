import type { MouseEvent, ReactNode } from "react";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

export function Row({
  label,
  sub,
  value,
  lead,
  right,
  onClick,
  go,
  mono,
  danger,
  on,
  disabled,
  testId,
  className,
}: {
  label: ReactNode;
  sub?: ReactNode;
  value?: ReactNode;
  lead?: ReactNode;
  right?: ReactNode;
  onClick?: (e: MouseEvent<HTMLElement>) => void;
  go?: boolean;
  mono?: boolean;
  danger?: boolean;
  on?: boolean;
  disabled?: boolean;
  testId?: string;
  className?: string;
}) {
  const words = cx(mono && "mono", danger && "red");
  const body = (
    <>
      {lead}
      {sub ? (
        <span className="grow">
          <span className={cx("one block", words)}>{label}</span>
          <span className="t-sub t2 one block">{sub}</span>
        </span>
      ) : (
        <span className={cx("grow one", words)}>{label}</span>
      )}
      {right}
      {value !== undefined && <span className="val one">{value}</span>}
      {go && (
        <span className="chev">
          <Icon name="chevR" size={13} weight={2.6} />
        </span>
      )}
    </>
  );
  const kind = cx(value !== undefined && "k-val", mono && "k-code", on && "on", className);
  return onClick ? (
    <button
      type="button"
      className={kind || undefined}
      disabled={disabled}
      onClick={onClick}
      data-testid={testId}
    >
      {body}
    </button>
  ) : (
    <div className={kind || undefined} data-testid={testId}>
      {body}
    </div>
  );
}
