import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";

/** One row of the Inbox (design system 65): the avatar, then the project and the age, the ask in up to two lines,
 * and where it comes from. No buttons: a tap opens the item's page. */
export function InboxRow({
  avatar,
  project,
  ask,
  from,
  fromMono,
  age,
  selected,
  onClick,
}: {
  avatar: ReactNode;
  project: string;
  ask: string;
  from: string;
  fromMono?: boolean;
  age: string;
  selected?: boolean;
  onClick?: () => void;
}) {
  return (
    <div
      role="button"
      tabIndex={0}
      className={cx("irow", selected && "on")}
      onClick={onClick}
      onKeyDown={(e) => e.key === "Enter" && onClick?.()}
      data-testid="inbox-row"
    >
      <span className="iav">{avatar}</span>
      <span className="itx">
        <span className="m">
          <b>{project}</b>
          <span data-age="">{age}</span>
        </span>
        <span className="a">{ask}</span>
        {from && <span className={cx("c", fromMono && "mono")}>{from}</span>}
      </span>
    </div>
  );
}
