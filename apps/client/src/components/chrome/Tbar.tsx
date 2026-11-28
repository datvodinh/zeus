import { type ReactNode } from "react";
import { useWide } from "../../hooks/useWide.ts";

/** The toolbar. On a phone: a nav row of round glass buttons with the title centered, or (large) the iOS large title below it. */
export function Tbar({
  title,
  left,
  right,
  sub,
  large,
}: {
  title: ReactNode;
  left?: ReactNode;
  right?: ReactNode;
  sub?: ReactNode;
  large?: boolean;
}) {
  const wide = useWide();
  if (!wide)
    return (
      <>
        <div className="nav pnav">
          {!large && (
            <div className="ttl">
              <span className="t-hl" data-testid="title">
                {title}
              </span>
              {sub && (
                <small className="l2" style={{ fontSize: 12, lineHeight: "15px" }}>
                  {sub}
                </small>
              )}
            </div>
          )}
          {left}
          <span className="sp" />
          {right}
        </div>
        {large && (
          <div className="lt">
            <div className="t-lt" data-testid="title">
              {title}
            </div>
          </div>
        )}
      </>
    );
  return (
    <div className="tbar">
      {left}
      <span className="tt">
        <b data-testid="title">{title}</b>
        {sub && <small>{sub}</small>}
      </span>
      <span className="sp" />
      {right}
    </div>
  );
}
