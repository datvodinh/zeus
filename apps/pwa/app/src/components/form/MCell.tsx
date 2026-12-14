import type { ReactNode } from "react";

const clip = { overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" } as const;

export function MCell({
  label,
  sub,
  value,
  right,
  onClick,
  testId,
  mono,
}: {
  label: ReactNode;
  /** A second line under the label, as the Apple apps' Cell(sub:). */
  sub?: ReactNode;
  value?: ReactNode;
  right?: ReactNode;
  onClick?: () => void;
  testId?: string;
  mono?: boolean;
}) {
  const body = (
    <>
      {sub ? (
        <span className="col" style={{ minWidth: 0, flex: 1 }}>
          <span className={mono ? "mono" : undefined} style={clip}>
            {label}
          </span>
          <small className="l2" style={clip}>
            {sub}
          </small>
        </span>
      ) : (
        <span className={mono ? "mono" : undefined} style={{ minWidth: 0, ...clip }}>
          {label}
        </span>
      )}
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
