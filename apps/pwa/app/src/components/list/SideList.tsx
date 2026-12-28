import { cx } from "@app/ui";
import type { KeyboardEvent, ReactNode } from "react";

interface SideListProps {
  title: string;
  right?: ReactNode;
  foot?: ReactNode;
  children: ReactNode;
  away?: boolean;
  onKeyDown?: (e: KeyboardEvent<HTMLElement>) => void;
  testId?: string;
}

/** A list beside the strip of icons. Its title stands on the line of all bars, in line with the names in its rows. */
export function SideList({ title, right, foot, children, away, onKeyDown, testId }: SideListProps) {
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
    <nav
      className={cx("slist", away && "away")}
      aria-label={title}
      inert={away}
      onKeyDown={onKeyDown}
      data-testid={testId}
    >
      <header className="slist-top">
        <h2 className="t-strong one" data-testid={away ? undefined : "side-title"}>
          {title}
        </h2>
        {right}
      </header>
      <div className="plist">{children}</div>
      {foot}
    </nav>
  );
}
