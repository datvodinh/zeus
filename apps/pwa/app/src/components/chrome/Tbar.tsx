import type { ReactNode } from "react";
import { usePlace } from "../../hooks/usePlace.ts";
import { useWideWindow } from "../../hooks/useWide.ts";

/**
 * The toolbar. On a phone: a nav row of round glass buttons with the title centered, or (large) the iOS large title
 * below it. Wide, the Mac's toolbar line: 52 tall, the title 17 semibold in the center, the buttons as 36 glass
 * circles at the ends; in the pane, the same row at the pane's width; embedded, nothing.
 */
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
  const wide = useWideWindow();
  const place = usePlace();
  if (wide && place === "embedded") return null;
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
    <div className={place === "pane" ? "tbar ptbar" : "tbar"}>
      <span className="tl">{left}</span>
      <span className="tt">
        <b data-testid="title">{title}</b>
        {sub && <small>{sub}</small>}
      </span>
      <span className="tr">{right}</span>
    </div>
  );
}
