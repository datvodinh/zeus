import type { HTMLAttributes, ReactNode } from "react";

/** Your accent bubble: `reply` is the message it answers, on one line over your words; `chips` hang off its lower
 * edge; `bubble` carries the bubble's own handlers (the hold menu). */
export function YouMessage({
  text,
  quote,
  reply,
  chips,
  bubble,
}: {
  text: ReactNode;
  quote?: ReactNode;
  reply?: ReactNode;
  chips?: ReactNode;
  bubble?: HTMLAttributes<HTMLDivElement>;
}) {
  return (
    <>
      {quote && <div className="mequote">{quote}</div>}
      <div {...bubble} className={chips ? "me hangs" : "me"} data-testid="you-message">
        {reply}
        {text}
        {chips}
      </div>
    </>
  );
}
