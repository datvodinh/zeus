import type { HTMLAttributes, ReactNode } from "react";
import { cx } from "../../lib/cx.ts";

export function YouMessage({
  text,
  quote,
  reply,
  chips,
  waiting,
  bubble,
}: {
  text: ReactNode;
  quote?: ReactNode;
  reply?: ReactNode;
  chips?: ReactNode;
  waiting?: boolean;
  bubble?: HTMLAttributes<HTMLDivElement>;
}) {
  return (
    <>
      {quote}
      <div {...bubble} className={cx("me", waiting && "wait", !!chips && "hangs")} data-testid="you-message">
        {reply}
        <div>{text}</div>
        {chips}
      </div>
    </>
  );
}
