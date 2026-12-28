import { cx } from "@app/ui";
import type { KeyboardEvent, ReactNode } from "react";

interface SideListProps {
  title: string;
  right?: ReactNode;
  foot?: ReactNode;
  children: ReactNode;
  away?: boolean;
  /** Its title stays where it is while the list goes, for a page that has the same one there. */
  stands?: boolean;
  onKeyDown?: (e: KeyboardEvent<HTMLElement>) => void;
  testId?: string;
}

/** A list beside the strip of icons. The line of all bars is the window's own over it, so its title has a row below that, in
 *  line with the first icon. */
export function SideList({ title, right, foot, children, away, stands, onKeyDown, testId }: SideListProps) {
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
    <nav
      className={cx("slist", away && "away", stands && "stands")}
      aria-label={title}
      inert={away}
      onKeyDown={onKeyDown}
      data-testid={testId}
    >
      <header className="slist-top">
        <h2 className="one" data-testid={away ? undefined : "side-title"}>
          {title}
        </h2>
        {right}
      </header>
      <div className="plist">{children}</div>
      {foot}
    </nav>
  );
}
