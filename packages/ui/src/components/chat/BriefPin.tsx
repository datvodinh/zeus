import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

export function BriefPin({
  title = "Morning brief",
  items,
}: {
  title?: string;
  items: { label: string; state: string }[];
}) {
  return (
    <div className="pin" data-testid="brief">
      <b className="t-hl" style={{ fontSize: 14 }}>
        {title}
      </b>
      {items.map((it) => (
        <div key={it.label} className={cx("ck", it.state === "done" && "d", it.state === "now" && "n")}>
          <i>{it.state === "done" && <Icon name="check" size="xs" className="" />}</i>
          {it.label}
        </div>
      ))}
    </div>
  );
}
