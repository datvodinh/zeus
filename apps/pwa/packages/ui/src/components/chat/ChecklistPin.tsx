import type { CSSProperties } from "react";
import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

/** A plan's steps (design system 69): a check on a light circle when done, a dot in the working color for the one
 * in hand, a ring to do. Once the thread is at rest none is in hand: a step it left at "now" is drawn as not done. */
export function ChecklistPin({
  steps,
  rested = false,
}: {
  steps: { text: string; state: string }[];
  rested?: boolean;
}) {
  return (
    <div className="pin" data-testid="checklist">
      {steps.map((s, i) => (
        <div
          key={i}
          className={cx("ck", s.state === "done" && "d", s.state === "now" && !rested && "n")}
          style={{ "--i": i } as CSSProperties}
        >
          <i>{s.state === "done" && <Icon name="check" size="xs" />}</i>
          <span>{s.text}</span>
        </div>
      ))}
    </div>
  );
}
