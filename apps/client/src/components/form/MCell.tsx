import { type ReactNode } from "react";

export function MCell({
  label,
  value,
  right,
  onClick,
  testId,
  mono,
}: {
  label: ReactNode;
  value?: ReactNode;
  right?: ReactNode;
  onClick?: () => void;
  testId?: string;
  mono?: boolean;
}) {
  const body = (
    <>
      <span
        className={mono ? "mono" : undefined}
        style={{ minWidth: 0, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}
      >
        {label}
      </span>
      {right ?? (value !== undefined && <span className="v">{value}</span>)}
    </>
  );
  if (onClick)
    return (
      <button
        type="button"
        className="mcell"
        onClick={onClick}
        data-testid={testId}
        style={{ width: "100%", textAlign: "left" }}
      >
        {body}
      </button>
    );
  return (
    <div className="mcell" data-testid={testId}>
      {body}
    </div>
  );
}
