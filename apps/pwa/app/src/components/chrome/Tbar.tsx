import type { ReactNode } from "react";
import { usePlace } from "../../hooks/usePlace.ts";
import { useWideWindow } from "../../hooks/useWide.ts";

/** The toolbar: on a phone the iPhone's nav row, title centered; wide, the Mac's 52 tall toolbar line; in the pane the
 * same row at the pane's width; embedded (a tab of the Overview, at any width), nothing. */
export function Tbar({
  title,
  left,
  right,
  sub,
}: {
  title: ReactNode;
  left?: ReactNode;
  right?: ReactNode;
  sub?: ReactNode;
}) {
  const wide = useWideWindow();
  const place = usePlace();
  if (place === "embedded") return null;
  if (!wide)
    return (
      <div className="nav pnav">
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
        {left}
        <span className="sp" />
        {right}
      </div>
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
