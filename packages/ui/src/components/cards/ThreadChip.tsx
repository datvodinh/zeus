import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

export function ThreadChip({
  title,
  status,
  screen,
  inverted,
  onClick,
}: {
  title: string;
  state?: string;
  status: string;
  screen?: ReactNode;
  inverted?: boolean;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className={cx("tc", inverted && "inv")}
      onClick={onClick}
      data-testid="thread-chip"
      style={{ textAlign: "left", width: "100%" }}
    >
      {!inverted && <span className="th">{screen}</span>}
      <span className="tx">
        <b>{title}</b>
        <small>{status}</small>
      </span>
      <Icon name="chevR" size="s" />
    </button>
  );
}
