import { type ReactNode } from "react";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";
import { Radio } from "../basics/Radio.tsx";
import { Toggle } from "../basics/Toggle.tsx";

export function Cell({
  title,
  subtitle,
  value,
  accessory = "none",
  mono,
  destructive,
  onClick,
  on,
  onToggle,
  children,
  testId,
}: {
  title: ReactNode;
  subtitle?: ReactNode;
  value?: ReactNode;
  accessory?: "chevron" | "toggle" | "radio" | "none";
  mono?: boolean;
  destructive?: boolean;
  onClick?: () => void;
  on?: boolean;
  onToggle?: (on: boolean) => void;
  children?: ReactNode;
  testId?: string;
}) {
  const body = (
    <>
      <span className="tx">
        <b className={cx(mono && "mono", destructive && "red")}>{title}</b>
        {subtitle && <small>{subtitle}</small>}
      </span>
      {value !== undefined && <span className="val">{value}</span>}
      {children}
      {accessory === "chevron" && <Icon name="chevR" className="chev" />}
      {accessory === "toggle" && (
        <Toggle on={!!on} onChange={onToggle} label={typeof title === "string" ? title : "Toggle"} />
      )}
      {accessory === "radio" && <Radio on={!!on} />}
    </>
  );
  return onClick ? (
    <button
      type="button"
      className="cell ni"
      onClick={onClick}
      data-testid={testId}
      style={{ width: "100%", textAlign: "left" }}
    >
      {body}
    </button>
  ) : (
    <div className="cell ni" data-testid={testId}>
      {body}
    </div>
  );
}
